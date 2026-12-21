//! Score complete Korean assertions; never concatenate the long rule prefix.
include!("../../nli055/src/model.rs");
impl Trial {
    pub fn assertion(&mut self, text: &str, hypothesis: &str) -> Result<[f32; 3]> {
        let (tokenizer, network) = self.nli.as_mut().context("NLI unavailable")?;
        let encoded = tokenizer
            .encode((text, hypothesis), true)
            .map_err(|e| anyhow!("{e}"))?;
        ensure!((4..=510).contains(&encoded.len()), "TOKEN_LIMIT");
        let ids: Vec<i64> = encoded.get_ids().iter().map(|v| *v as i64).collect();
        let logits = predict(network, &ids, &["logits"])?.remove(0);
        ensure!(
            logits.len() == 3 && logits.iter().all(|x| x.is_finite()),
            "RELATION_FAILED"
        );
        let high = logits.iter().copied().fold(f32::NEG_INFINITY, f32::max);
        let a = [0, 1, 2].map(|i| (logits[i] - high).exp());
        let sum = a.iter().sum::<f32>();
        Ok(a.map(|x| x / sum))
    }
}
