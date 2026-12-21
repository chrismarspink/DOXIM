//! v1.3 decision library. Trusted host binds each receipt and verifies exceptions.
//! Never deserialize findings, authority or grade directly from a TEXT client.
use serde::Serialize;
use sha2::{Digest, Sha256};
use std::collections::{BTreeMap as Map, BTreeSet as Set};
pub fn digest(x: impl AsRef<[u8]>) -> String {
    format!("{:x}", Sha256::digest(x))
}
#[derive(Debug, Copy, Clone, PartialEq, Eq, PartialOrd, Ord, Serialize)]
pub enum Level {
    O,
    S,
    C,
}
use Level::*;
#[derive(Debug, Copy, Clone, PartialEq, Eq, PartialOrd, Ord, Serialize)]
pub enum Stage {
    Direct,
    Graph,
    Ai,
}
#[derive(Debug, Copy, Clone, PartialEq, Eq, Serialize)]
pub enum AiRole {
    Shadow,
    RequiredAlarm,
}
#[derive(Debug, Clone, Serialize)]
pub struct Policy {
    pub org: String,
    pub task: String,
    pub revision: String,
    pub bundle: String,
    pub from: u64,
    pub until: u64,
    pub ai: AiRole,
    pub calibrated: bool,
    pub people_to_c: Option<usize>,
    pub records_to_c: Option<usize>,
}
impl Policy {
    pub fn snapshot(&self) -> String {
        digest(serde_json::to_vec(self).unwrap())
    }
}
#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
pub struct Binding {
    pub run: String,
    pub copy: String,
    pub org: String,
    pub task: String,
    pub snapshot: String,
    pub at: u64,
}
#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
pub struct Part {
    pub id: String,
    pub bytes: usize,
    pub hash: String,
}
impl Part {
    pub fn new(id: &str, t: &[u8]) -> Self {
        Self {
            id: id.into(),
            bytes: t.len(),
            hash: digest(t),
        }
    }
}
#[derive(Debug, Clone)]
pub struct Manifest {
    pub binding: Binding,
    pub expected: Vec<Part>,
    pub sealed: bool,
}
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Serialize)]
pub struct Anchor {
    pub part: String,
    pub start: usize,
    pub end: usize,
    pub kind: String,
    #[serde(skip_serializing)]
    pub owner: Option<String>,
}
#[derive(Debug, Copy, Clone, PartialEq, Eq, PartialOrd, Ord, Serialize)]
pub enum Strength {
    Verified,
    Possible,
    Observe,
}
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Serialize)]
pub struct Finding {
    pub key: Anchor,
    pub source: Stage,
    pub rule: String,
    pub level: Level,
    pub strength: Strength,
    pub personal: bool,
}
#[derive(Clone, Debug, Serialize)]
pub struct Receipt {
    pub part: Part,
    pub readable: bool,
    pub checked: Map<Stage, usize>,
    pub findings: Vec<Finding>,
    pub issues: Vec<String>,
}
#[derive(Clone, Copy, PartialEq, Eq, Debug, PartialOrd, Ord)]
pub enum Relief {
    VerifiedRelease,
    AllCopiesMasked,
    Disputed,
    Revoked,
}
#[derive(Debug, Clone)]
pub struct Exception {
    pub scope: Binding,
    pub key: Anchor,
    pub action: Relief,
    pub authority_checked: bool,
    pub reference: String,
    pub from: u64,
    pub until: u64,
}
#[derive(Debug, Default, Serialize)]
pub struct Count {
    pub people_min: usize,
    pub people_max: usize,
    pub records_min: usize,
    pub records_max: usize,
}
#[derive(Debug, Serialize)]
pub struct Trace {
    pub evidence: Vec<Finding>,
    pub exceptions: Vec<String>,
    pub state: &'static str,
}
#[derive(Debug, Serialize)]
pub struct Decision {
    pub binding: Binding,
    pub status: &'static str,
    pub grade: Option<&'static str>,
    pub floor: Option<Level>,
    pub upper: Option<Level>,
    pub protection: Option<Level>,
    pub storage: &'static str,
    pub transfer: &'static str,
    pub reasons: Set<String>,
    pub count: Count,
    pub trace: Vec<Trace>,
    pub observed: Vec<Finding>,
}
fn count(records: &[(Anchor, bool)]) -> Count {
    let mut known = Set::new();
    let mut possible = Set::new();
    let mut unresolved = 0;
    let mut n = 0;
    for (k, certain) in records {
        n += usize::from(*certain);
        if let Some(v) = &k.owner {
            possible.insert(v);
            if *certain {
                known.insert(v);
            }
        } else {
            unresolved += 1
        }
    }
    Count {
        people_min: known.len().max(usize::from(n > 0)),
        people_max: possible.len() + unresolved,
        records_min: n,
        records_max: records.len(),
    }
}
pub fn decide(
    p: &Policy,
    job: &Manifest,
    items: &[(Binding, Receipt)],
    exceptions: &[Exception],
    finished: bool,
) -> Decision {
    let b = &job.binding;
    let mut d = Decision {
        binding: b.clone(),
        grade: None,
        status: "PENDING",
        floor: None,
        upper: None,
        protection: None,
        storage: "EXTERNAL_POLICY",
        transfer: "EXTERNAL_POLICY",
        reasons: Set::new(),
        count: Count::default(),
        trace: vec![],
        observed: vec![],
    };
    if !finished {
        return d;
    }
    let mut failures = Set::<String>::new();
    let invalid_scope = [
        b.run.as_str(),
        &b.copy,
        &b.org,
        &b.task,
        &p.revision,
        &p.bundle,
    ]
    .iter()
    .any(|x| x.trim().is_empty())
        || b.org != p.org
        || b.task != p.task
        || b.snapshot != p.snapshot()
        || b.at < p.from
        || b.at >= p.until
        || p.people_to_c == Some(0)
        || p.records_to_c == Some(0);
    if invalid_scope {
        failures.insert("POLICY_OR_SCOPE".into());
    }
    if p.ai == AiRole::RequiredAlarm && !p.calibrated {
        failures.insert("NO_APPROVED_MODEL".into());
    }
    let expected: Map<_, _> = job.expected.iter().map(|v| (&v.id, v)).collect();
    if !job.sealed
        || expected.is_empty()
        || expected.len() != job.expected.len()
        || job
            .expected
            .iter()
            .any(|a| a.id.trim().is_empty() || a.bytes == 0 || a.hash.len() != 64)
    {
        failures.insert("MANIFEST".into());
    }
    let mut seen = Set::new();
    let mut facts: Map<Anchor, Set<Finding>> = Map::new();
    for (binding, r) in items {
        let part = &r.part;
        if b != binding || expected.get(&part.id).copied() != Some(part) || invalid_scope {
            failures.insert("INVALID_RECEIPT".into());
            continue;
        }
        if !seen.insert(&part.id) {
            failures.insert("DUPLICATE_RECEIPT".into());
        }
        if !r.readable {
            failures.insert("UNREADABLE".into());
        }
        failures.extend(r.issues.iter().cloned());
        for stage in [Stage::Direct, Stage::Graph, Stage::Ai] {
            if stage == Stage::Ai && p.ai == AiRole::Shadow {
                continue;
            }
            if r.checked.get(&stage) != Some(&part.bytes) {
                failures.insert(format!("INCOMPLETE_{stage:?}"));
            }
        }
        for f in &r.findings {
            if f.source == Stage::Ai
                && (p.ai == AiRole::Shadow
                    || !p.calibrated
                    || r.checked.get(&Stage::Ai) != Some(&part.bytes))
            {
                d.observed.push(f.clone());
                continue;
            }
            if f.key.part != part.id
                || f.key.start >= f.key.end
                || f.key.end > part.bytes
                || f.rule.trim().is_empty()
                || f.key.kind.trim().is_empty()
                || f.key.owner.as_ref().is_some_and(|x| x.trim().is_empty())
            {
                failures.insert("INVALID_ANCHOR".into());
                continue;
            }
            if f.strength == Strength::Observe || f.level == O {
                d.observed.push(f.clone());
                continue;
            }
            let mut fact = f.clone();
            if fact.source == Stage::Ai {
                fact.strength = Strength::Possible;
                fact.personal = false;
            }
            facts.entry(fact.key.clone()).or_default().insert(fact);
        }
    }
    if seen.len() != expected.len() {
        failures.insert("MISSING_PART".into());
    }
    let mut ex = Map::<Anchor, Set<(String, Relief)>>::new();
    for e in exceptions {
        if &e.scope != b
            || !e.authority_checked
            || e.reference.trim().is_empty()
            || e.from >= e.until
            || b.at < e.from
            || b.at >= e.until
            || !facts.contains_key(&e.key)
        {
            d.reasons.insert("EXCEPTION_IGNORED".into());
            continue;
        }
        ex.entry(e.key.clone())
            .or_default()
            .insert((e.reference.clone(), e.action));
    }
    let (mut low, mut high) = (O, O);
    let mut active = vec![];
    for (k, records) in facts {
        let actions = ex.remove(&k).unwrap_or_default();
        let approved = actions
            .iter()
            .any(|(_, a)| matches!(a, Relief::VerifiedRelease | Relief::AllCopiesMasked));
        let conflict = actions
            .iter()
            .any(|(_, a)| *a == Relief::Disputed || approved && *a == Relief::Revoked);
        let mut state = "POSSIBLE";
        if approved && !conflict {
            state = "EXCEPTED"
        } else {
            let highest = records.iter().map(|f| f.level).max().unwrap();
            high = high.max(highest);
            if !conflict {
                if let Some(c) = records
                    .iter()
                    .filter(|f| f.strength == Strength::Verified)
                    .map(|f| f.level)
                    .max()
                {
                    low = low.max(c);
                    state = if c < highest {
                        "PARTIAL_SUPPORT"
                    } else {
                        "VERIFIED"
                    };
                }
            } else {
                state = "DISPUTED";
                d.reasons.insert("EXCEPTION_DISPUTE".into());
            }
            if records.iter().any(|f| f.personal) {
                active.push((
                    k,
                    !conflict
                        && records
                            .iter()
                            .any(|f| f.personal && f.strength == Strength::Verified),
                ));
            }
        }
        d.trace.push(Trace {
            evidence: records.into_iter().collect(),
            exceptions: actions.into_iter().map(|x| x.0).collect(),
            state,
        });
    }
    d.count = count(&active);
    for (kind, min, max, threshold) in [
        (
            "PEOPLE",
            d.count.people_min,
            d.count.people_max,
            p.people_to_c,
        ),
        (
            "RECORDS",
            d.count.records_min,
            d.count.records_max,
            p.records_to_c,
        ),
    ] {
        if let Some(n) = threshold {
            if min >= n {
                low = C;
                d.reasons.insert(format!("{kind}_CONFIRMED"));
            }
            if max >= n {
                high = C;
                if min < n {
                    d.reasons.insert(format!("{kind}_UNCERTAIN"));
                }
            }
        }
    }
    d.floor = (low != O).then_some(low);
    d.status = if !failures.is_empty() {
        "INCOMPLETE"
    } else {
        "COMPLETE"
    };
    d.upper = Some(if failures.is_empty() { high } else { C });
    d.protection = d.upper.filter(|&z| z != O);
    d.grade = Some(if !failures.is_empty() {
        d.reasons.extend(failures);
        "REVIEW"
    } else if low != high {
        d.reasons.insert("MATERIAL_UNCERTAINTY".into());
        "REVIEW"
    } else {
        d.reasons.insert(
            if low == O {
                "NO_PROTECTION_EVIDENCE"
            } else {
                "SUPPORTED"
            }
            .into(),
        );
        match low {
            C => "C",
            S => "S",
            O => "O",
        }
    });
    d.observed.sort();
    d
}
