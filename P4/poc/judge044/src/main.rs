mod ai;
mod detect;
use anyhow::{ensure, Result};
use doxim_p4_044::*;
use serde_json::json;
use std::{
    io::{self, BufRead},
    path::PathBuf,
    time::{Instant, SystemTime, UNIX_EPOCH},
};
const MAX: usize = 20 * 1024 * 1024;
fn main() -> Result<()> {
    let start = Instant::now();
    let args: Vec<_> = std::env::args().collect();
    let mode = args.get(1).map(|s| s.as_str()).unwrap_or("inspect");
    let full = matches!(mode, "inspect" | "compare" | "metrics");
    ensure!(
        full || matches!(mode, "empty" | "direct" | "graph" | "ai" | "judge"),
        "inspect|compare|metrics|empty|direct|graph|ai|judge [pack-root]"
    );
    let assets = args
        .get(2)
        .map(PathBuf::from)
        .unwrap_or_else(|| "../lab043/pack".into());
    let direct = if full || mode == "direct" {
        Some(detect::Direct::new()?)
    } else {
        None
    };
    let graph = if full || mode == "graph" {
        Some(detect::Graph::new()?)
    } else {
        None
    };
    let mut net = if full || mode == "ai" {
        Some(ai::Model::open(&assets)?)
    } else {
        None
    };
    let bundle = digest(concat!(
        include_str!("../meta.json"),
        include_str!("../graph.json"),
        include_str!("../direct.json"),
        include_str!("lib.rs"),
        include_str!("ai.rs"),
        include_str!("main.rs"),
        include_str!("detect.rs"),
        include_str!("tok.rs")
    ));
    let base = Policy {
        org: "LAB".into(),
        task: "KOREAN_TEXT".into(),
        revision: "v1.3-poc044".into(),
        bundle,
        from: 0,
        until: u64::MAX,
        ai: AiRole::Shadow,
        calibrated: false,
        people_to_c: None,
        records_to_c: None,
    };
    let alarm = Policy {
        ai: AiRole::RequiredAlarm,
        calibrated: true,
        revision: "SIMULATION-ONLY".into(),
        ..base.clone()
    };
    let nonce = SystemTime::now().duration_since(UNIX_EPOCH)?.as_nanos();
    eprintln!(
        "{}",
        json!({"mode":mode,"init_ms":start.elapsed().as_secs_f64()*1000.0,"bundle":base.bundle,"scope":"POC_ONLY"})
    );
    let mut input = io::stdin().lock();
    let mut line = Vec::new();
    for ix in 0usize.. {
        line.clear();
        if input.read_until(b'\n', &mut line)? == 0 {
            break;
        }
        let txt: String = match serde_json::from_slice(if ix == 0 {
            line.strip_prefix(b"\xef\xbb\xbf").unwrap_or(&line)
        } else {
            &line
        }) {
            Ok(x) => x,
            Err(_) => {
                println!(
                    "{}",
                    json!({"status":"INCOMPLETE","grade":"REVIEW","reason":"BAD_TEXT_INPUT"})
                );
                continue;
            }
        };
        if txt.len() > MAX {
            println!(
                "{}",
                json!({"status":"INCOMPLETE","grade":"REVIEW","reason":"TEXT_LIMIT"})
            );
            continue;
        }
        let total = Instant::now();
        let part = Part::new("body", txt.as_bytes());
        let mut r = Receipt {
            part,
            readable: !txt.trim().is_empty() && !txt.contains(['\0', '\u{fffd}']),
            checked: Default::default(),
            findings: vec![],
            issues: vec![],
        };
        if !txt.chars().any(|c| ('가'..='힣').contains(&c)) {
            r.issues.push("OUTSIDE_KOREAN_TEXT".into())
        }
        let t = Instant::now();
        if let Some(v) = &direct {
            if v.scan(&txt, &mut r).is_err() {
                r.issues.push("DIRECT_CAPACITY".into())
            }
        }
        let du = t.elapsed().as_nanos();
        let t = Instant::now();
        if let Some(v) = &graph {
            if v.scan(&txt, &mut r).is_err() {
                r.issues.push("GRAPH_CAPACITY".into())
            }
        }
        let gu = t.elapsed().as_nanos();
        let t = Instant::now();
        let run = net.as_mut().and_then(|n| n.infer(&txt, &mut r).ok());
        let au = t.elapsed().as_nanos();
        let mut out = json!({"n":txt.len(),"model":run,"direct_ns":du,"graph_ns":gu,"ai_ns":au});
        if full || mode == "judge" {
            let decide_one = |p: &Policy, receipt: Receipt| {
                let binding = Binding {
                    run: format!("{nonce}-{}-{ix}", std::process::id()),
                    copy: receipt.part.hash.clone(),
                    org: p.org.clone(),
                    task: p.task.clone(),
                    snapshot: p.snapshot(),
                    at: (nonce / 1_000_000_000) as u64,
                };
                let job = Manifest {
                    binding: binding.clone(),
                    expected: vec![receipt.part.clone()],
                    sealed: true,
                };
                decide(p, &job, &[(binding, receipt)], &[], true)
            };
            let t = Instant::now();
            let d = decide_one(&base, r.clone());
            out["judge_ns"] = json!(t.elapsed().as_nanos());
            out["total_ns"] = json!(total.elapsed().as_nanos());
            out["checked"] = json!(r.checked);
            if full {
                if mode != "inspect" {
                    let sim = decide_one(&alarm, r);
                    out["simulation"] = json!(sim.grade);
                    if mode == "compare" {
                        out["alarm_assumed_only"] = json!(sim);
                    }
                }
                if mode == "metrics" {
                    out["grade"] = json!(d.grade);
                    out["status"] = json!(d.status);
                    out["reasons"] = json!(d.reasons);
                    out["floor"] = json!(d.floor);
                    out["upper"] = json!(d.upper);
                    out["facts"] = json!(d.trace.len());
                } else {
                    out["shadow_only"] = json!(d);
                }
            }
        }
        println!("{out}");
    }
    Ok(())
}
