include!("tok.rs");
use anyhow::{ensure, Result};
use doxim_p4_044::*;
use ort::{session::Session, value::Tensor};
use std::{fs, path::Path};
pub struct Model {
    dict: Dict,
    prefix: Vec<i64>,
    net: Session,
}
#[derive(serde::Serialize)]
pub struct Run {
    pub suggestion: &'static str,
    pub windows: usize,
    pub tokens: usize,
    pub unknown: usize,
    pub complete: bool,
}
impl Model {
    pub fn open(pack: &Path) -> Result<Self> {
        let pins: serde_json::Value = serde_json::from_str(include_str!("../meta.json"))?;
        let assets = pack.join("assets");
        let f = pack.join("G/standalone.onnx");
        let dll = assets.join("onnxruntime.dll");
        let tok = assets.join("tokenizer.json");
        for (k, path) in [("model", &f), ("dll", &dll), ("tokenizer", &tok)] {
            ensure!(
                Some(digest(fs::read(path)?).as_str()) == pins[k].as_str(),
                "mismatched asset {k}"
            );
        }
        let mut v: serde_json::Value = serde_json::from_slice(&fs::read(tok)?)?;
        let dict: Dict = serde_json::from_value(v["model"]["vocab"].take())?;
        let mut prefix = vec![2];
        for t in tokenize(&PROMPT.chars().collect::<Vec<_>>(), &dict) {
            prefix.push(t.0)
        }
        ensure!(prefix.len() < 447);
        let env = ort::init_from(dll.canonicalize()?)
            .map_err(|e| anyhow::anyhow!("{e}"))?
            .build()
            .map_err(|e| anyhow::anyhow!("{e}"))?;
        let net = Session::builder(&env)
            .map_err(|e| anyhow::anyhow!("{e}"))?
            .with_intra_threads(1)
            .map_err(|e| anyhow::anyhow!("{e}"))?
            .with_inter_threads(1)
            .map_err(|e| anyhow::anyhow!("{e}"))?
            .commit_from_file(f)
            .map_err(|e| anyhow::anyhow!("{e}"))?;
        Ok(Self { dict, prefix, net })
    }
    pub fn infer(&mut self, text: &str, r: &mut Receipt) -> Result<Run> {
        let chars: Vec<_> = text.chars().collect();
        let pos: Vec<_> = text
            .char_indices()
            .map(|x| x.0)
            .chain([text.len()])
            .collect();
        let tokens = tokenize(&chars, &self.dict);
        let nt = tokens.len();
        let unknown = tokens.iter().filter(|x| x.0 == 1).count();
        let complete = unknown < nt && !tokens.iter().any(|&(x, l, h)| x == 1 && h - l > 100);
        let cap = 512 - self.prefix.len() - 1;
        let (mut lo, mut hi, mut runs, mut winner) = (0, 0, 0, 1);
        let pref = [2, 0, 1, 3];
        let labels = ["S", "O", "REVIEW", "C"];
        while hi < nt {
            ensure!(lo <= hi);
            let prev = hi;
            hi = nt.min(lo + cap);
            ensure!(hi > prev);
            let mut win = self.prefix.clone();
            win.extend(tokens[lo..hi].iter().map(|x| x.0));
            win.push(3);
            let n = win.len();
            ensure!(n <= 512);
            let a = Tensor::from_array(([1usize, n], win))?;
            let b = Tensor::from_array(([1usize, n], vec![1_i64; n]))?;
            let o = self
                .net
                .run(ort::inputs!["input_ids"=>a,"attention_mask"=>b])?;
            let scores = o
                .get("grade")
                .ok_or_else(|| anyhow::anyhow!("no grade"))?
                .try_extract_tensor::<f32>()?
                .1;
            ensure!(scores.len() == 4 && scores.iter().all(|x| x.is_finite()));
            let best = (0..4)
                .reduce(|a, b| if scores[b] > scores[a] { b } else { a })
                .unwrap();
            if pref[best] > pref[winner] {
                winner = best
            }
            if best != 1 {
                r.findings.push(Finding {
                    key: Anchor {
                        part: r.part.id.clone(),
                        start: pos[tokens[lo].1],
                        end: pos[tokens[hi - 1].2],
                        kind: "MODEL_WINDOW_ONLY".into(),
                        owner: None,
                    },
                    source: Stage::Ai,
                    rule: format!("G-42017-{}", labels[best]),
                    strength: Strength::Possible,
                    level: if best == 0 { Level::S } else { Level::C },
                    personal: false,
                });
            }
            runs += 1;
            if hi == nt {
                break;
            }
            lo = hi - 64;
        }
        if complete {
            r.checked.insert(Stage::Ai, text.len());
        }
        Ok(Run {
            suggestion: if complete { labels[winner] } else { "REVIEW" },
            windows: runs,
            tokens: nt,
            unknown,
            complete,
        })
    }
}
