//! Local JSON-lines adapter. Scope and assets come only from trusted host configuration.
#[path = "../../judge044/src/detect.rs"]
mod detect;

#[path = "../../split058/src/model.rs"]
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
    model: Trial,
    items: BTreeMap<String, Vec<Item>>,
    space: String,
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Assertions {
    target: String,
    detail: String,
    state: String,
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Rules {
    ontology_sha256: String,
    rules: BTreeMap<String, Assertions>,
}
struct App {
    assertions: Rules,
    mode: String,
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
    fn open(dir: &Path, scope: String, lab: bool, mode: String) -> Result<Self> {
        let pack: Assets = serde_json::from_slice(&fs::read(dir.join("pack.json"))?)?;
        for k in ["ort", "sr", "srtok", "srhead", "ontology", "nli", "nlitok"] {
            ensure!(pack.contains_key(k), "missing asset binding: {}", k);
        }
        ensure!(pack.len() == 7, "unexpected model in NLI test pack");
        let env = ort::init_from(asset(&pack, "ort")?)?.build()?;
        ensure!(MODES.contains(&mode.as_str()), "bad lab policy");
        let source = fs::read_to_string(dir.join("assertions.json"))?;
        let assertions: Rules = serde_json::from_str(&source)?;
        ensure!(
            assertions.ontology_sha256 == pack["ontology"].sha256,
            "ontology mismatch"
        );
        let relation = format!(
            "{}|{}|{}|{}",
            mode,
            pack["nli"].sha256,
            pack["nlitok"].sha256,
            digest(source)
        );
        let policy = digest(format!(
            "{}|{}|{}|{}|{}|{}|{}",
            VERSION,
            PLAN,
            relation,
            pack["ort"].sha256,
            pack["ontology"].sha256,
            include_str!("../../judge044/graph.json"),
            include_str!("../../judge044/direct.json")
        ));
        Ok(Self {
            assertions,
            mode,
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
        debug_assert_eq!(k, SR);
        let keys: &[&str] = &["sr", "srtok", "srhead"];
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
        ensure!(
            bank.rules.len() == self.assertions.rules.len(),
            "incomplete rule list"
        );
        let mut model = Trial::open(&self.env, &self.pack, key, "nli")?;
        let mut items: BTreeMap<String, Vec<Item>> = BTreeMap::new();
        let mut seen = std::collections::BTreeSet::new();
        let mut unique_ids = std::collections::BTreeSet::new();
        for rule in bank.rules {
            ensure!(unique_ids.insert(rule.id.clone()), "duplicate rule");
            let row = self
                .assertions
                .rules
                .get(&rule.id)
                .context("missing rule assertions")?;
            ensure!(
                [&row.target, &row.detail, &row.state]
                    .iter()
                    .all(|x| !x.trim().is_empty()),
                "empty assertion"
            );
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
        ensure!(r.model == SR, "UNKNOWN_MODEL");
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
            let run_pair = needs_pair(&self.mode, raw, direct);
            let probs = if run_pair {
                let row = self
                    .assertions
                    .rules
                    .get(&rule.id)
                    .context("missing assertions")?;
                [&row.target, &row.detail, &row.state]
                    .into_iter()
                    .map(|h| active.model.assertion(&text, h))
                    .collect::<Result<Vec<_>>>()?
            } else {
                Vec::new()
            };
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
        // The same frozen scores are adjudicated by each policy before any answer sheet is read.
        let initial_receipt = rec.clone();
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
            !needs_pair(&self.mode, raw, direct),
            &self.mode,
        )?;
        let mut variants = BTreeMap::new();
        for policy in MODES {
            let grade = if policy == self.mode || probs.is_empty() {
                decision.grade
            } else {
                let mut alt = initial_receipt.clone();
                let mut decision = assess(
                    &text,
                    &org,
                    &r.task,
                    &r.request_id,
                    &self.policy,
                    &mut alt,
                    rule,
                    raw,
                    &probs,
                    false,
                    policy,
                )?;
                ensure!(decision.status == "COMPLETE", "incomplete alternative");
                decision.grade.take()
            };
            variants.insert(policy, grade);
        }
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
                json!({"id":r.request_id,"raw":raw,"initial":direct_or_raw,"direct":source(direct),"top":rule.id,"level":rule.grade,"parent":rule.parent,"count":items.len(),"cos":sim,"pair":probs,"variants":variants,"arm":self.mode,"rules_us":rules_us,"model_us":net_us,"pair_us":pair_us,"load_us":us,"elapsed_us":started.elapsed().as_micros()})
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
        resp["evidence"] = evidence(&rec, &text, rule, probs.is_empty())?;
        resp["protection"] = match decision.grade {
            Some("O") => json!(["RELEASE_APPROVAL_UNKNOWN"]),
            Some("REVIEW") => json!(["CHECK_REQUIRED"]),
            _ => json!(["PROTECTED_CONTENT"]),
        };
        Ok(resp)
    }
}
// One raw input and one retrieved rule. Preserve all three independent outputs.
fn needs_pair(mode: &str, raw: &str, direct: Level) -> bool {
    MODES.contains(&mode) && raw == "O" && direct == Level::O
}
fn supports(p: &[f32; 3]) -> bool {
    p[0] >= p[1].max(p[2])
}
fn alert(p: &[[f32; 3]]) -> bool {
    p.len() == 3 && supports(&p[1]) && (supports(&p[0]) || supports(&p[2]))
}
const MODES: [&str; 5] = ["review", "strict", "paired", "alert", "single"];
// Policy has no access to grade labels, case ids, site names or document text.
fn promote(mode: &str, p: &[[f32; 3]]) -> bool {
    if p.len() != 3 || !p.iter().all(|r| r.iter().all(|v| v.is_finite())) {
        return false;
    }
    let ent = |r: &[f32; 3]| r[0] > r[1].max(r[2]);
    let neutral = |r: &[f32; 3]| r[1] > r[0].max(r[2]);
    let unopposed = p.iter().all(|r| ent(r) || neutral(r));
    match mode {
        "strict" => p.iter().all(ent),
        "paired" => unopposed && alert(p),
        "alert" => alert(p),
        "single" => unopposed && p.iter().any(ent),
        _ => false,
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
    p: &[[f32; 3]],
    bypass: bool,
    mode: &str,
) -> Result<Decision> {
    ensure!(
        (bypass && p.is_empty()) || (!bypass && raw == "O" && p.len() == 3),
        "relation shape"
    );
    let uncertain = raw != "O" || alert(p);
    let upgraded = !bypass && raw == "O" && promote(mode, p);
    let corroborated = upgraded || (bypass && matches!(raw, "C" | "S"));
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
    if upgraded {
        d.reasons.insert("LAB_NLI_RULE_SUPPORT".into());
        for (role, s) in ["TARGET", "DETAIL", "STATE"].iter().zip(p) {
            let label = if supports(s) {
                "SUPPORTED"
            } else if s[2] > s[1] {
                "CONTRADICTED"
            } else {
                "NEUTRAL"
            };
            d.reasons.insert(format!("NLI_{role}_{label}"));
        }
        if d.status == "COMPLETE" && d.grade == Some(source(lvl)) {
            d.reasons.insert("NLI_O_UPGRADED".into());
        }
    }
    if bypass {
        d.reasons.insert("LAB_ONLY_NO_RELATION".to_owned());
        if corroborated {
            d.reasons.insert("RANK1_PROPOSAL_ONLY".to_owned());
        }
    }
    Ok(d)
}
fn evidence(r: &Receipt, t: &str, rule: &Rule, skipped: bool) -> Result<Value> {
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
        // APPLIES here describes only the laboratory selection rule, not a verified agency rule.
        let id = if skipped && f.key.kind == "AGENCY_CRITERION" && relation == "APPLIES" {
            format!("LAB_RANK1/{}", f.rule)
        } else if !skipped && f.key.kind == "AGENCY_CRITERION" && relation == "APPLIES" {
            format!("LAB_NLI/{}", f.rule)
        } else {
            f.rule.clone()
        };
        out.push(json!({"part_id":"text-1","start":start,"end":end,"level":source(f.level),"rule_id":id,"relation":relation,"source_ref":authority}));
    }
    Ok(json!(out))
}
fn main() -> Result<()> {
    let args: Vec<_> = env::args().collect();
    ensure!(
        args.len() == 4 && args[2] == "--lab",
        "promote-nli-trial <asset folder> --lab <strict|paired|review|alert|single>"
    );
    let mut app = App::open(Path::new(&args[1]), args[2].clone(), true, args[3].clone())?;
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

#[cfg(test)]
mod checks {
    use super::*;
    #[test]
    fn combination() {
        let e = [0.7, 0.1, 0.2];
        let n = [0.1, 0.7, 0.2];
        let c = [0.1, 0.2, 0.7];
        assert!(alert(&[e, e, n]) && alert(&[n, e, e]) && alert(&[e, e, c]));
        assert!(!alert(&[e, n, e]) && !alert(&[n, e, n]) && !alert(&[n, n, c]) && !alert(&[]));
    }
    #[test]
    fn authority() {
        let e = [0.72, 0.21, 0.07];
        let n = [0.1, 0.7, 0.2];
        let c = [0.1, 0.2, 0.7];
        let tie = [0.5, 0.5, 0.0];
        for a in [e, n, c] {
            for b in [e, n, c] {
                for d in [e, n, c] {
                    let p = [a, b, d];
                    assert_eq!(promote("strict", &p), a == e && b == e && d == e);
                    assert_eq!(
                        promote("paired", &p),
                        b == e && (a == e || d == e) && !p.contains(&c)
                    );
                    assert_eq!(promote("alert", &p), b == e && (a == e || d == e));
                    assert_eq!(promote("single", &p), p.contains(&e) && !p.contains(&c));
                    assert!(!promote("review", &p));
                }
            }
        }
        assert!(!promote("strict", &[tie, e, e]));
        for mode in MODES {
            assert!(!promote(mode, &[]));
        }
    }
    #[test]
    fn routing_matrix() {
        for raw in ["C", "S", "O"] {
            for direct in [Level::C, Level::S, Level::O] {
                assert!(!needs_pair("none", raw, direct));
                for mode in MODES {
                    assert_eq!(
                        needs_pair(mode, raw, direct),
                        raw == "O" && direct == Level::O
                    );
                }
            }
        }
    }
}
