//! Local JSON-lines adapter. Scope and assets come only from trusted host configuration.
#[path = "../../judge044/src/detect.rs"]
mod detect;
mod model;
use anyhow::{ensure, Context, Result};
use doxim_p4_044::*;
use model::*;
use serde::Deserialize;
use serde_json::{json, Value};
use std::{
    collections::BTreeMap,
    env, fs,
    io::{self, BufRead, Write},
    path::Path,
    time::Instant,
};
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Request {
    schema_version: String,
    request_id: String,
    task: String,
    model: String,
    input: Input,
}
#[derive(Deserialize)]
#[serde(tag = "type", deny_unknown_fields)]
enum Input {
    TEXT { text: String },
    FILE { file_id: String },
}
#[derive(Deserialize)]
struct Rule {
    org: String,
    id: String,
    grade: String,
    parent: String,
    text: String,
}
#[derive(Deserialize)]
struct Bank {
    paths: BTreeMap<String, String>,
    rules: Vec<Rule>,
}
struct Item {
    rule: Rule,
    vec: Vec<f32>,
}
struct Active {
    model: Model,
    items: BTreeMap<String, Vec<Item>>,
    space: String,
}
struct App {
    env: ort::environment::Environment,
    pack: Assets,
    active: Option<Active>,
    root: std::path::PathBuf,
    direct: detect::Direct,
    graph: detect::Graph,
    scope: String,
    lab: bool,
    policy: String,
}
fn level(x: &str) -> Level {
    match x {
        "C" => Level::C,
        "S" => Level::S,
        _ => Level::O,
    }
}
fn source(x: Level) -> &'static str {
    match x {
        Level::C => "C",
        Level::S => "S",
        _ => "O",
    }
}
fn valid_id(s: &str) -> bool {
    !s.trim().is_empty() && s.len() <= 256 && !s.chars().any(char::is_control)
}
fn regular_file_key(k: &str) -> bool {
    !k.is_empty()
        && k.len() <= 128
        && k.bytes()
            .all(|c| c.is_ascii_alphanumeric() || c == b'-' || c == b'_')
}
const PLAN: &str = include_str!("../../study052/policy.json");
const DRAFT: &str = "1.0-draft";
const VERSION: &str = env!("CARGO_PKG_VERSION");
const MAX_TEXT: usize = 20 * 1024 * 1024;
fn memory_text(root: &Path, data: Input) -> Result<String> {
    let t = match data {
        Input::TEXT { text } => text,
        Input::FILE { file_id } => {
            ensure!(regular_file_key(&file_id), "INVALID_FILE_ID");
            let base = root.join("files").canonicalize()?;
            let path = base.join(format!("{file_id}.txt")).canonicalize()?;
            ensure!(
                path.starts_with(&base)
                    && path.is_file()
                    && path.metadata()?.len() <= MAX_TEXT as u64,
                "INVALID_FILE"
            );
            fs::read_to_string(path)?
        }
    };
    ensure!(
        !t.trim().is_empty() && t.len() <= MAX_TEXT && !t.contains('\0'),
        "INVALID_TEXT"
    );
    Ok(t)
}
impl App {
    fn open(dir: &Path, scope: String, lab: bool) -> Result<Self> {
        let pack: Assets = serde_json::from_slice(&fs::read(dir.join("pack.json"))?)?;
        for k in [
            "sr", "ko", "eg", "ontology", "pair", "proj", "vocab", "srhead", "ep", "weights",
            "egtok", "srtok", "cal",
        ] {
            ensure!(pack.contains_key(k), "missing asset binding")
        }
        let env = ort::init_from(asset(&pack, "ort")?)?.build()?;
        let policy = digest(format!(
            "{}|{}|{}|{}|{}|{}|{}",
            VERSION,
            PLAN,
            pack["pair"].sha256,
            pack["ko"].sha256,
            pack["ontology"].sha256,
            include_str!("../../judge044/graph.json"),
            include_str!("../../judge044/direct.json")
        ));
        Ok(Self {
            env,
            pack,
            active: None,
            scope,
            lab,
            root: dir.to_owned(),
            direct: detect::Direct::new()?,
            graph: detect::Graph::new()?,
            policy,
        })
    }
    fn revision(&self, k: &str) -> String {
        let keys: &[&str] = match k {
            SR => &["sr", "srtok", "srhead"],
            KO => &["ko", "vocab", "proj"],
            _ => &["eg", "weights", "egtok", "cal", "ep"],
        };
        digest(
            keys.iter()
                .map(|x| self.pack[*x].sha256.as_str())
                .collect::<String>(),
        )
    }
    fn load(&mut self, key: &str) -> Result<()> {
        if self.active.as_ref().is_some_and(|v| v.model.key == key) {
            return Ok(());
        }
        self.active = None;
        let bank: Bank = serde_json::from_slice(&fs::read(asset(&self.pack, "ontology")?)?)?;
        ensure!(
            bank.paths.len() == 8
                && (1..=8).all(|n| bank
                    .paths
                    .get(&format!("FOI-{n}"))
                    .is_some_and(|x| !x.trim().is_empty())),
            "ontology incomplete"
        );
        let mut model = Model::open(&self.env, &self.pack, key)?;
        let mut items: BTreeMap<String, Vec<Item>> = BTreeMap::new();
        let mut seen = std::collections::BTreeSet::new();
        for rule in bank.rules {
            if !self.lab && rule.org != self.scope {
                continue;
            }
            ensure!(
                valid_id(&rule.id)
                    && valid_id(&rule.org)
                    && seen.insert((rule.org.clone(), rule.id.clone()))
                    && bank.paths.contains_key(&rule.parent)
                    && matches!(rule.grade.as_str(), "C" | "S")
                    && !rule.text.trim().is_empty(),
                "invalid rule"
            );
            let (_, vec) = model.run(&rule.text, false)?;
            items
                .entry(rule.org.clone())
                .or_default()
                .push(Item { rule, vec });
        }
        ensure!(!items.is_empty(), "unknown scope");
        let space = format!("{}-{}", key, self.revision(key));
        self.active = Some(Active {
            model,
            items,
            space,
        });
        Ok(())
    }
    fn handle(&mut self, r: Request) -> Result<Value> {
        ensure!(
            r.schema_version == DRAFT && valid_id(&r.request_id) && valid_id(&r.task),
            "INVALID_REQUEST"
        );
        ensure!(matches!(r.model.as_str(), SR | KO | EG), "UNKNOWN_MODEL");
        let org = if self.lab { &r.task } else { &self.scope };
        let org = org.to_owned();
        let mut resp = json!({"schema_version":DRAFT,"request_id":r.request_id,"model":r.model,"grade":"REVIEW","coverage":"INCOMPLETE","ontology":{"version":self.pack["ontology"].sha256,"status":"INCOMPLETE"},"versions":{"model":self.revision(&r.model),"policy":self.policy,"judge":VERSION,"embedding_space":null},"evidence":[],"reasons":["CHECK_FAILED"],"protection":["CHECK_REQUIRED"],"storage":"EXTERNAL_POLICY","transfer":"EXTERNAL_POLICY"});
        let started = Instant::now();
        let text = match memory_text(&self.root, r.input) {
            Ok(t) => t,
            Err(_) => {
                resp["reasons"] = json!(["INPUT_UNREADABLE"]);
                return Ok(resp);
            }
        };
        let a = Instant::now();
        if let Err(err) = self.load(&r.model) {
            if self.lab {
                eprintln!("startup failed: {err}")
            }
            resp["ontology"]["status"] = json!("UNAVAILABLE");
            resp["reasons"] = json!(["MODEL_OR_ONTOLOGY_UNAVAILABLE"]);
            return Ok(resp);
        }
        let us = a.elapsed().as_micros();
        let active = self.active.as_mut().unwrap();
        resp["versions"]["embedding_space"] = json!(active.space);
        let Some(items) = active.items.get(&org) else {
            resp["ontology"]["status"] = json!("UNAVAILABLE");
            resp["reasons"] = json!(["SCOPE_UNAVAILABLE"]);
            return Ok(resp);
        };
        let t = Instant::now();
        let part = Part::new("text-1", text.as_bytes());
        let mut rec = Receipt {
            part: part.clone(),
            readable: true,
            checked: BTreeMap::new(),
            findings: vec![],
            issues: vec![],
        };
        if self.direct.scan(&text, &mut rec).is_err() || self.graph.scan(&text, &mut rec).is_err() {
            resp["reasons"] = json!(["RULE_CHECK_FAILED"]);
            return Ok(resp);
        }
        let direct = rec
            .findings
            .iter()
            .filter(|x| x.source == Stage::Direct)
            .map(|x| x.level)
            .max()
            .unwrap_or(Level::O);
        let rules_us = t.elapsed().as_micros();
        let tick = Instant::now();
        let result = (|| -> Result<_> {
            let (raw, q) = active.model.run(&text, true)?;
            let net_us = tick.elapsed().as_micros();
            let mut best = None;
            for x in items {
                ensure!(x.vec.len() == q.len(), "SPACE_MISMATCH");
                let sim: f32 = x.vec.iter().zip(&q).map(|(a, b)| a * b).sum();
                ensure!(sim.is_finite());
                if best.is_none_or(|(_, s)| sim > s) {
                    best = Some((&x.rule, sim))
                }
            }
            let (rule, sim) = best.context("no eligible rules")?;
            let pair_at = Instant::now();
            let probs = active.model.pair(&text, &rule.text)?;
            Ok((raw, net_us, rule, sim, probs, pair_at.elapsed().as_micros()))
        })();
        let (raw, net_us, rule, sim, probs, pair_us) = match result {
            Ok(v) => v,
            Err(e) => {
                let msg = e.to_string();
                resp["reasons"] = json!([match msg.as_str() {
                    "TOKEN_LIMIT" => "TOKEN_LIMIT",
                    "UNKNOWN_TOKENS" => "UNKNOWN_TOKENS",
                    _ => "MODEL_CHECK_FAILED",
                }]);
                if self.lab {
                    eprintln!("inference failed: {e}")
                }
                return Ok(resp);
            }
        };
        rec.checked.insert(Stage::Ai, text.len());
        let decision = assess(
            &text,
            &org,
            &r.task,
            &r.request_id,
            &self.policy,
            &mut rec,
            rule,
            raw,
            &probs,
        )?;
        let direct_or_raw = if direct == Level::C {
            "C"
        } else if direct == Level::S && raw != "C" {
            "S"
        } else {
            raw
        };
        if self.lab {
            eprintln!(
                "{}",
                json!({"id":r.request_id,"raw":raw,"initial":direct_or_raw,"direct":source(direct),"top":rule.id,"level":rule.grade,"parent":rule.parent,"count":items.len(),"cos":sim,"pair":probs,"rules_us":rules_us,"model_us":net_us,"pair_us":pair_us,"load_us":us,"elapsed_us":started.elapsed().as_micros()})
            );
        }
        resp["coverage"] = json!(decision.status);
        resp["ontology"]["status"] = json!(if decision.status == "COMPLETE" {
            "CHECKED"
        } else {
            "INCOMPLETE"
        });
        resp["grade"] = json!(decision.grade);
        resp["reasons"] = json!(decision.reasons);
        resp["evidence"] = evidence(&rec, &text, rule)?;
        resp["protection"] = match decision.grade {
            Some("O") => json!(["RELEASE_APPROVAL_UNKNOWN"]),
            Some("REVIEW") => json!(["CHECK_REQUIRED"]),
            _ => json!(["PROTECTED_CONTENT"]),
        };
        Ok(resp)
    }
}
fn assess(
    t: &str,
    org: &str,
    task: &str,
    id: &str,
    revision: &str,
    r: &mut Receipt,
    rule: &Rule,
    raw: &str,
    p: &[f32],
) -> Result<Decision> {
    let threshold = serde_json::from_str::<Value>(PLAN)?["apply_min"]
        .as_f64()
        .context("threshold")? as f32;
    let applies = p[0] >= threshold;
    let uncertain = p[0] >= p[1].max(p[2]) || raw != "O";
    let corroborated = applies && matches!(raw, "C" | "S");
    let lvl = level(&rule.grade);
    let positive = if corroborated {
        Strength::Verified
    } else if uncertain {
        Strength::Possible
    } else {
        Strength::Observe
    };
    r.findings.push(Finding {
        source: Stage::Graph,
        rule: rule.id.clone(),
        level: lvl,
        strength: positive,
        personal: false,
        key: Anchor {
            part: r.part.id.clone(),
            start: 0,
            end: t.len(),
            kind: "AGENCY_CRITERION".to_string(),
            owner: None,
        },
    });
    if !corroborated && raw == "C" && lvl == Level::S {
        r.findings.push(Finding {
            source: Stage::Ai,
            rule: "AI_UNRESOLVED".into(),
            level: Level::C,
            strength: Strength::Possible,
            personal: false,
            key: Anchor {
                part: r.part.id.clone(),
                start: 0,
                end: t.len(),
                kind: "MODEL_WARNING".into(),
                owner: None,
            },
        });
    }
    let policy = Policy {
        org: org.into(),
        task: task.into(),
        revision: revision.into(),
        bundle: revision.into(),
        from: 0,
        until: u64::MAX,
        ai: AiRole::RequiredAlarm,
        calibrated: true,
        people_to_c: None,
        records_to_c: None,
    };
    let binding = Binding {
        run: id.into(),
        copy: r.part.hash.clone(),
        org: org.into(),
        task: task.into(),
        snapshot: policy.snapshot(),
        at: std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)?
            .as_secs(),
    };
    let job = Manifest {
        binding: binding.clone(),
        expected: vec![r.part.clone()],
        sealed: true,
    };
    let mut d = decide(&policy, &job, &[(binding, r.clone())], &[], true);
    if positive == Strength::Possible {
        d.reasons.insert(
            if raw == "O" {
                "O_RULE_CONFLICT"
            } else {
                "UNCONFIRMED_RULE"
            }
            .into(),
        );
    }
    Ok(d)
}
fn evidence(r: &Receipt, t: &str, rule: &Rule) -> Result<Value> {
    let mut out = vec![];
    for f in &r.findings {
        if f.source == Stage::Ai || f.level == Level::O {
            continue;
        }
        let start = t
            .get(..f.key.start)
            .context("invalid evidence")?
            .chars()
            .count();
        let end = t
            .get(..f.key.end)
            .context("invalid evidence")?
            .chars()
            .count();
        let authority = if f.key.kind == "AGENCY_CRITERION" {
            format!("{}:{}", rule.org, rule.parent)
        } else {
            format!("P4-044:{:?}", f.source)
        };
        let relation = match f.strength {
            Strength::Verified => "APPLIES",
            Strength::Possible => "UNRESOLVED",
            Strength::Observe => "NOT_APPLICABLE",
        };
        out.push(json!({"part_id":"text-1","start":start,"end":end,"level":source(f.level),"rule_id":f.rule,"relation":relation,"source_ref":authority}));
    }
    Ok(json!(out))
}
fn main() -> Result<()> {
    let args: Vec<_> = env::args().collect();
    ensure!(
        args.len() == 3,
        "ai-adapter <asset folder> <trusted organization | --lab>"
    );
    let mut app = App::open(Path::new(&args[1]), args[2].clone(), args[2] == "--lab")?;
    let mut out = io::BufWriter::new(io::stdout().lock());
    for line in io::stdin().lock().lines() {
        let line = line?;
        let value = match serde_json::from_str::<Request>(&line) {
            Ok(r) => {
                let id = r.request_id.clone();
                app.handle(r).unwrap_or_else(|err|json!({"request_id":id,"error":match err.to_string().as_str(){"UNKNOWN_MODEL"=>"UNKNOWN_MODEL",_=>"INVALID_REQUEST"}}))
            }
            Err(_) => json!({"error":"INVALID_REQUEST"}),
        };
        writeln!(out, "{value}")?;
        out.flush()?;
    }
    Ok(())
}
