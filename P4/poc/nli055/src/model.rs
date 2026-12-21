// Same frozen SetFit recipe, onnx sessions and tokenizers as 0.5.4.
// The two alternative arms must not allocate the old relation network.
include!("../../ai-adapter/src/model.rs");
pub struct Trial {
    pub key: String,
    original: Option<Model>,
    sr: Option<Sr>,
    nli: Option<(Tokenizer, Session)>,
}
impl Trial {
    pub fn open(env: &Environment, p: &Assets, key: &str, mode: &str) -> Result<Self> {
        ensure!(key == SR);
        if mode == "ko" {
            return Ok(Trial {
                key: key.to_owned(),
                original: Some(Model::open(env, p, key)?),
                sr: None,
                nli: None,
            });
        }
        let sr = Sr {
            t: tokenizer(p, "srtok")?,
            net: session(env, p, "sr")?,
            head: session(env, p, "srhead")?,
        };
        let nli = match mode {
            "nli" => Some((tokenizer(p, "nlitok")?, session(env, p, "nli")?)),
            "none" => None,
            _ => bail!("unknown trial"),
        };
        Ok(Trial {
            key: key.to_owned(),
            original: None,
            sr: Some(sr),
            nli,
        })
    }
    pub fn run(&mut self, text: &str, query: bool) -> Result<(&'static str, Vec<f32>)> {
        if let Some(o) = self.original.as_mut() {
            return o.run(text, query);
        }
        let m = self.sr.as_mut().context("SetFit")?;
        let ids = tokens(&m.t, text, 512)?;
        let v = predict(&mut m.net, &ids, &["sentence_embedding"])?.remove(0);
        ensure!(v.len() == 768);
        let tag = if query {
            arg(&head(&mut m.head, v.clone(), 3)?, &["C", "O", "S"])?
        } else {
            ""
        };
        Ok((tag, unit(v)?))
    }
    pub fn pair(&mut self, text: &str, rule: &str) -> Result<Vec<f32>> {
        if let Some(o) = self.original.as_mut() {
            return o.pair(text, rule);
        }
        let Some((tok, net)) = self.nli.as_mut() else {
            return Ok(Vec::new());
        };
        let hypothesis = format!("이 문서에는 다음에 해당하는 구체적인 정보가 담겨 있다. {rule}");
        let encoded = tok
            .encode((text, hypothesis.as_str()), true)
            .map_err(|e| anyhow!("{e}"))?;
        ensure!(encoded.len() > 3 && encoded.len() <= 510, "TOKEN_LIMIT");
        let ids: Vec<i64> = encoded.get_ids().iter().map(|v| *v as i64).collect();
        let l = predict(net, &ids, &["logits"])?.remove(0);
        ensure!(l.len() == 3);
        let max = l.iter().copied().fold(f32::NEG_INFINITY, f32::max);
        let mut scores: Vec<f32> = l.into_iter().map(|v| (v - max).exp()).collect();
        let sum = scores.iter().sum::<f32>();
        ensure!(sum.is_finite() && sum > 0.);
        for x in &mut scores {
            *x /= sum;
        }
        Ok(scores)
    }
}
