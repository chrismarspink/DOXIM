use anyhow::{anyhow, bail, ensure, Context, Result};
use ort::{environment::Environment, session::Session, value::Tensor};
use serde::Deserialize;
use serde_json::Value;
use sha2::{Digest, Sha256};
use std::{
    collections::BTreeMap,
    fs,
    path::{Path, PathBuf},
};
use tokenizers::Tokenizer;
pub const KO: &str = "koelectra";
pub const SR: &str = "sroberta-setfit";
pub const EG: &str = "eg1-jev";
#[derive(Deserialize)]
pub struct Asset {
    path: PathBuf,
    pub sha256: String,
}
pub type Assets = BTreeMap<String, Asset>;
pub fn asset<'a>(p: &'a Assets, k: &str) -> Result<&'a Path> {
    let a = p.get(k).context("asset absent")?;
    let mut f = fs::File::open(&a.path)?;
    let mut sha = Sha256::new();
    std::io::copy(&mut f, &mut sha)?;
    ensure!(
        format!("{:x}", sha.finalize()) == a.sha256,
        "asset mismatch {k}"
    );
    Ok(&a.path)
}
fn read(p: &Assets, k: &str) -> Result<Value> {
    Ok(serde_json::from_slice(&fs::read(asset(p, k)?)?)?)
}
fn session(env: &Environment, p: &Assets, k: &str) -> Result<Session> {
    let path = asset(p, k)?;
    Ok(Session::builder(env)?
        .with_intra_threads(1)
        .map_err(|e| anyhow!("{e}"))?
        .with_inter_threads(1)
        .map_err(|e| anyhow!("{e}"))?
        .commit_from_file(path)?)
}
fn tokenizer(p: &Assets, k: &str) -> Result<Tokenizer> {
    let mut t = Tokenizer::from_file(asset(p, k)?).map_err(|e| anyhow!("{e}"))?;
    t.with_truncation(None).map_err(|e| anyhow!("{e}"))?;
    t.with_padding(None);
    Ok(t)
}
fn tokens(t: &Tokenizer, x: &str, cap: usize) -> Result<Vec<i64>> {
    let enc = t.encode(x, true).map_err(|e| anyhow!("{e}"))?;
    ensure!(enc.len() > 2 && enc.len() <= cap, "TOKEN_LIMIT");
    Ok(enc.get_ids().iter().map(|x| *x as i64).collect())
}
mod wp {
    include!("../../judge044/baseline-044/src/tok.rs");
    pub struct Vocab(pub Dict, pub Vec<i64>);
    impl Vocab {
        pub fn new(d: Dict) -> Self {
            let mut pre = vec![2];
            pre.extend(
                tokenize(&PROMPT.chars().collect::<Vec<_>>(), &d)
                    .iter()
                    .map(|x| x.0),
            );
            Self(d, pre)
        }
        pub fn ids(&self, t: &str) -> Option<Vec<i64>> {
            let z = tokenize(&t.chars().collect::<Vec<_>>(), &self.0);
            if z.is_empty()
                || z.iter().all(|x| x.0 == 1)
                || z.iter().any(|v| v.0 == 1 && v.2 - v.1 > 100)
            {
                None
            } else {
                Some(z.iter().map(|x| x.0).collect())
            }
        }
    }
}
fn predict(net: &mut Session, x: &[i64], keys: &[&str]) -> Result<Vec<Vec<f32>>> {
    let n = x.len();
    let t = Tensor::from_array(([1, n], x.to_vec()))?;
    let mask = Tensor::from_array(([1, n], vec![1i64; n]))?;
    let o = net.run(ort::inputs!["input_ids"=>t,"attention_mask"=>mask])?;
    keys.iter()
        .map(|k| {
            let v = o
                .get(*k)
                .context("missing output")?
                .try_extract_tensor::<f32>()?
                .1;
            ensure!(
                !v.is_empty() && v.iter().all(|x| x.is_finite()),
                "invalid tensor"
            );
            Ok(v.to_vec())
        })
        .collect()
}
fn head(net: &mut Session, x: Vec<f32>, n: usize) -> Result<Vec<f32>> {
    let z = Tensor::from_array(([1, x.len()], x))?;
    let o = net.run(ort::inputs!["x"=>z])?;
    let y = o[0].try_extract_tensor::<f32>()?.1;
    ensure!(y.len() == n && y.iter().all(|v| v.is_finite()), "bad head");
    Ok(y.to_vec())
}
fn unit(mut v: Vec<f32>) -> Result<Vec<f32>> {
    let norm = v.iter().map(|x| x * x).sum::<f32>().sqrt();
    ensure!(norm.is_finite() && norm > 1e-8, "zero vector");
    v.iter_mut().for_each(|x| *x /= norm);
    Ok(v)
}
fn arg(x: &[f32], labels: &[&'static str]) -> Result<&'static str> {
    ensure!(x.len() == labels.len() && !x.is_empty(), "label order");
    Ok(labels[(1..x.len()).fold(0, |a, b| if x[b] > x[a] { b } else { a })])
}
struct Eg {
    t: Tokenizer,
    net: Session,
    prompt: String,
    query: String,
    doc: String,
    temp: f64,
    cs: f64,
    o: f64,
}
struct Sr {
    t: Tokenizer,
    net: Session,
    head: Session,
}
pub struct Model {
    pub key: String,
    ko: Session,
    vocab: wp::Vocab,
    relation: Session,
    proj: Option<Session>,
    sr: Option<Sr>,
    eg: Option<Eg>,
}
fn string(v: &Value, k: &str) -> Result<String> {
    Ok(v[k].as_str().context("prompt")?.to_owned())
}
impl Model {
    pub fn open(env: &Environment, p: &Assets, key: &str) -> Result<Self> {
        let d = serde_json::from_value(read(p, "vocab")?["model"]["vocab"].take())?;
        let mut z = Self {
            key: key.into(),
            ko: session(env, p, "ko")?,
            vocab: wp::Vocab::new(d),
            relation: session(env, p, "pair")?,
            proj: None,
            sr: None,
            eg: None,
        };
        match key {
            KO => z.proj = Some(session(env, p, "proj")?),
            SR => {
                z.sr = Some(Sr {
                    t: tokenizer(p, "srtok")?,
                    net: session(env, p, "sr")?,
                    head: session(env, p, "srhead")?,
                })
            }
            EG => {
                asset(p, "weights")?;
                let c = read(p, "cal")?;
                let e = read(p, "ep")?;
                z.eg = Some(Eg {
                    t: tokenizer(p, "egtok")?,
                    net: session(env, p, "eg")?,
                    prompt: string(&e, "prompt")?,
                    query: string(&e["embedding"], "query_prompt")?,
                    doc: string(&e["embedding"], "doc_prompt")?,
                    temp: c["temperature"].as_f64().context("temperature")?,
                    cs: c["tau_CS"].as_f64().context("tau")?,
                    o: c["tau_O"].as_f64().context("tau")?,
                });
            }
            _ => bail!("unregistered model"),
        }
        Ok(z)
    }
    fn ko(&mut self, text: &str, rule: Option<&str>) -> Result<(Vec<f32>, Vec<f32>)> {
        let first = self.vocab.1.len();
        let mut ids = self.vocab.1.clone();
        ids.extend(self.vocab.ids(text).context("UNKNOWN_TOKENS")?);
        ids.push(3);
        let mid = ids.len();
        if let Some(t) = rule {
            ids.extend(self.vocab.ids(t).context("RULE_TOKENS")?);
            ids.push(3)
        }
        ensure!(ids.len() <= 512, "TOKEN_LIMIT");
        let mut raw = predict(
            &mut self.ko,
            &ids,
            &[
                "grade",
                "/bb/encoder/layer.8/output/LayerNorm/LayerNormalization_output_0",
                "/bb/encoder/layer.11/output/LayerNorm/LayerNormalization_output_0",
            ],
        )?;
        let logits = raw.remove(0);
        ensure!(
            raw.iter().all(|v| v.len() == ids.len() * 256),
            "wrong ko network"
        );
        let mean = |lo: usize, hi: usize| -> Vec<f32> {
            let mut a = vec![0f64; 512];
            for (k, v) in raw.iter().enumerate() {
                for row in v[lo * 256..hi * 256].chunks_exact(256) {
                    for (j, x) in row.iter().enumerate() {
                        a[k * 256 + j] += *x as f64;
                    }
                }
            }
            a.iter().map(|x| (x / (hi - lo) as f64) as f32).collect()
        };
        let mut d = mean(first, mid - 1);
        if rule.is_some() {
            let q = mean(mid, ids.len() - 1);
            let diff = d
                .iter()
                .zip(&q)
                .map(|(x, y)| (x - y).abs())
                .collect::<Vec<_>>();
            let prod = d.iter().zip(&q).map(|(x, y)| x * y).collect::<Vec<_>>();
            d.extend(q);
            d.extend(diff);
            d.extend(prod);
        }
        Ok((logits, d))
    }
    pub fn pair(&mut self, text: &str, rule: &str) -> Result<Vec<f32>> {
        let (_, x) = self.ko(text, Some(rule))?;
        head(&mut self.relation, x, 3)
    }
    pub fn run(&mut self, text: &str, query: bool) -> Result<(&'static str, Vec<f32>)> {
        if let Some(m) = self.sr.as_mut() {
            let ids = tokens(&m.t, text, 512)?;
            let v = predict(&mut m.net, &ids, &["sentence_embedding"])?.remove(0);
            ensure!(v.len() == 768);
            let tag = if query {
                arg(&head(&mut m.head, v.clone(), 3)?, &["C", "O", "S"])?
            } else {
                ""
            };
            return Ok((tag, unit(v)?));
        }
        if let Some(m) = self.eg.as_mut() {
            let mut tag = "";
            if query {
                let ids = tokens(&m.t, &format!("{}{}", m.prompt, text), 1024)?;
                let l = predict(&mut m.net, &ids, &["logits"])?.remove(0);
                ensure!(l.len() == 3 && m.temp > 0.0);
                let max = l.iter().copied().fold(f32::NEG_INFINITY, f32::max);
                let p: Vec<_> = l
                    .iter()
                    .map(|v| ((*v - max) as f64 / m.temp).exp())
                    .collect();
                let s = p.iter().sum::<f64>();
                tag = if p[2] / s >= m.o {
                    "O"
                } else if p[0].max(p[1]) / s < m.cs {
                    "REVIEW"
                } else if p[0] >= p[1] {
                    "C"
                } else {
                    "S"
                };
            }
            let prefix = if query { &m.query } else { &m.doc };
            let ids = tokens(&m.t, &format!("{prefix}{text}"), 256)?;
            let v = predict(&mut m.net, &ids, &["embedding"])?.remove(0);
            ensure!(v.len() == 768);
            return Ok((tag, unit(v)?));
        }
        let (g, x) = self.ko(text, None)?;
        let v = head(self.proj.as_mut().context("projection")?, x, 192)?;
        Ok((arg(&g, &["S", "O", "REVIEW", "C"])?, unit(v)?))
    }
}
