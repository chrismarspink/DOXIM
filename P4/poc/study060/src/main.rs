//! Offline factorial trial. Scores are produced by frozen ONNX models outside
//! this process. Inputs intentionally have no gold, evidence label or group id.
mod anchors;
#[path = "../../judge044/src/detect.rs"]
mod detect;
use anyhow::{ensure, Result};
use doxim_p4_044::*;
use serde::Deserialize;
use serde_json::json;
use std::{
    collections::BTreeMap,
    io::{self, BufRead},
    time::Instant,
};
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Row {
    org: String,
    text: String,
    raw: [String; 2],
    rule: String,
    level: String,
    local: Option<[String; 2]>,
    full: String,
    alternate: Option<String>,
}
fn level(s: &str) -> Level {
    match s {
        "C" => Level::C,
        "S" => Level::S,
        _ => Level::O,
    }
}
fn add(
    r: &mut Receipt,
    stage: Stage,
    name: &str,
    grade: Level,
    strength: Strength,
    lo: usize,
    hi: usize,
) {
    r.findings.push(Finding {
        source: stage,
        rule: name.into(),
        level: grade,
        strength,
        personal: false,
        key: Anchor {
            part: r.part.id.clone(),
            start: lo,
            end: hi,
            kind: name.into(),
            owner: None,
        },
    })
}
fn complete(p: &str) -> bool {
    p.len() == 3 && p.bytes().all(|b| b"ENX".contains(&b))
}
fn has_detail(p: &str) -> bool {
    p.as_bytes()[1] == b'E'
}
fn supported(p: &str) -> bool {
    has_detail(p) && (p.starts_with('E') || p.ends_with('E'))
}
fn evaluate(
    d: &Row,
    receipt: &Receipt,
    extra: &[anchors::Mark],
    mask: u8,
    keep: bool,
) -> Result<(&'static str, &'static str)> {
    let mut r = receipt.clone();
    let j = usize::from(mask & 2 != 0);
    let raw = if keep && d.raw[j] == "O" {
        &d.raw[0]
    } else {
        &d.raw[j]
    };
    let first = r
        .findings
        .iter()
        .filter(|f| f.source == Stage::Direct)
        .map(|f| f.level)
        .max()
        .unwrap_or(Level::O);
    let eligible = raw == "O" && first == Level::O;
    let full = &d.full;
    let alt = d.alternate.as_deref().unwrap_or("NNN");
    let paired = supported(full);
    let candidate = eligible && !full.contains('X') && has_detail(full);
    let local = mask & 4 != 0 && candidate && d.local.as_ref().is_some_and(|v| v[j] != "O");
    let restated = mask & 8 != 0 && candidate && !alt.contains('X') && supported(alt);
    let mut why = "none";
    let agency = if raw != "O" {
        why = "primary";
        Strength::Verified
    } else if eligible && full == "EEE" {
        why = "strict";
        Strength::Verified
    } else if local && paired {
        why = "span+pair";
        Strength::Verified
    } else if restated && paired && alt == "EEE" {
        why = "paraphrase+pair";
        Strength::Verified
    } else if eligible && paired || local || restated {
        why = "partial";
        Strength::Possible
    } else {
        Strength::Observe
    };
    add(
        &mut r,
        Stage::Graph,
        &d.rule,
        level(&d.level),
        agency,
        0,
        d.text.len(),
    );
    if mask & 1 != 0 {
        for m in extra {
            add(
                &mut r,
                Stage::Direct,
                m.key,
                m.grade,
                Strength::Verified,
                m.lo,
                m.hi,
            )
        }
    }
    let p = Policy {
        org: d.org.clone(),
        task: d.org.clone(),
        revision: "trial".into(),
        bundle: "trial".into(),
        from: 0,
        until: u64::MAX,
        ai: AiRole::RequiredAlarm,
        calibrated: true,
        people_to_c: None,
        records_to_c: None,
    };
    let b = Binding {
        run: "factorial".into(),
        copy: r.part.hash.clone(),
        org: d.org.clone(),
        task: d.org.clone(),
        snapshot: p.snapshot(),
        at: 1,
    };
    let job = Manifest {
        binding: b.clone(),
        expected: vec![r.part.clone()],
        sealed: true,
    };
    let decision = decide(&p, &job, &[(b, r)], &[], true);
    ensure!(decision.status == "COMPLETE", "incomplete");
    Ok((decision.grade.unwrap(), why))
}
fn main() -> Result<()> {
    let direct = detect::Direct::new()?;
    let graph = detect::Graph::new()?;
    let roles = anchors::Filter::new()?;
    for line in io::stdin().lock().lines() {
        let d: Row = serde_json::from_str(&line?)?;
        ensure!(
            complete(&d.full)
                && d.alternate.as_deref().is_none_or(complete)
                && !d.text.trim().is_empty()
                && !d.org.is_empty()
                && !d.rule.is_empty()
                && matches!(d.level.as_str(), "C" | "S")
        );
        for v in d.raw.iter().chain(d.local.iter().flatten()) {
            ensure!(matches!(v.as_str(), "C" | "S" | "O"))
        }
        let mut rec = Receipt {
            part: Part::new("text-1", d.text.as_bytes()),
            readable: true,
            checked: BTreeMap::new(),
            findings: vec![],
            issues: vec![],
        };
        direct.scan(&d.text, &mut rec)?;
        graph.scan(&d.text, &mut rec)?;
        rec.checked.insert(Stage::Ai, d.text.len());
        let t = Instant::now();
        let ms = roles.scan(&d.text);
        let us = t.elapsed().as_micros();
        let mut results = vec![];
        for i in 0..16 {
            results.push(evaluate(&d, &rec, &ms, i, false)?)
        }
        results.push(evaluate(&d, &rec, &ms, 15, true)?);
        println!(
            "{}",
            json!({"variants":results,"hits":ms.iter().map(|m|(m.key,m.lo,m.hi)).collect::<Vec<_>>(),"us":us})
        )
    }
    Ok(())
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn nli_shape() {
        assert!(complete("EEN"));
        assert!(!complete("E"));
        assert!(!complete("EN?"));
        assert!(supported("NEE"));
        assert!(!supported("ENE"))
    }
    #[test]
    fn input_integrity() {
        assert!(serde_json::from_str::<Row>(r#"{"org":"lab","text":"test","raw":["O","O"],"rule":"r","level":"S","local":null,"full":"ENN","alternate":null,"gold":"C"}"#).is_err())
    }
}
