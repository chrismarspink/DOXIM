//! Read-only diagnostic: directly invoke unmodified production-test detectors.
mod detect {
    include!("../../../judge044/src/detect.rs");
    // Observation only; these names never change the evidence or grade.
    pub fn role_hits(g: &Graph, t: &str) -> Vec<Vec<String>> {
        let mut rows = vec![];
        let mut start = 0;
        for end in g
            .split
            .find_iter(t)
            .filter(|m| {
                m.as_str() != "." || !t[m.end()..].starts_with(|c: char| c.is_ascii_digit())
            })
            .map(|m| m.end())
            .chain([t.len()])
        {
            let clause = &t[start..end];
            start = end;
            if clause.trim().is_empty() {
                continue;
            }
            let s = clause.nfkc().collect::<String>();
            let mut hits = vec![];
            for (k, re) in &g.roles {
                if re.find_iter(&s).any(|m| {
                    !matches!(
                        (m.as_str().chars().next_back(), s[m.end()..].chars().next()),
                        (Some('점'), Some('검'))
                            | (Some('위'), Some('원'))
                            | (Some('등'), Some('급' | '록'))
                    )
                }) {
                    hits.push(k.to_owned());
                }
            }
            rows.push(hits);
        }
        rows
    }
}
use anyhow::{ensure, Result};
use doxim_p4_044::*;
use serde_json::{json, Value};
use std::{
    collections::BTreeMap,
    io::{self, BufRead},
};
fn main() -> Result<()> {
    let direct = detect::Direct::new()?;
    let graph = detect::Graph::new()?;
    for line in io::stdin().lock().lines() {
        let q: Value = serde_json::from_str(&line?)?;
        let t = q["text"].as_str().unwrap();
        let mut r = Receipt {
            part: Part::new("text-1", t.as_bytes()),
            readable: true,
            checked: BTreeMap::new(),
            findings: vec![],
            issues: vec![],
        };
        direct.scan(t, &mut r)?;
        graph.scan(t, &mut r)?;
        ensure!(r.checked[&Stage::Direct] == t.len() && r.checked[&Stage::Graph] == t.len());
        let hits:Vec<_>=r.findings.iter().map(|f|
    json!({"stage":format!("{:?}",f.source),"rule":f.rule,"level":format!("{:?}",f.level),"strength":format!("{:?}",f.strength)})).collect();
        println!(
            "{}",
            json!({"id":q["id"],"size":t.len(),"direct_bytes":r.checked[&Stage::Direct],"graph_bytes":r.checked[&Stage::Graph],"trace":detect::role_hits(&graph,t),"hits":hits})
        );
    }
    Ok(())
}
