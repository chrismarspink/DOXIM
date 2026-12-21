//! Offline proposal only. No file, user identity, approval or release APIs.
use serde::Deserialize;
use serde_json::{json, Value};
use std::io::{self, BufRead};

#[derive(Debug, PartialEq, Eq, PartialOrd, Ord, Copy, Clone, Deserialize, serde::Serialize)]
enum Level {
    O,
    S,
    C,
}
#[derive(Debug, PartialEq, Eq, Copy, Clone, Deserialize)]
#[serde(rename_all = "snake_case")]
enum Origin {
    Missing,
    Inferred,
    Exercise,
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Request {
    agency: String,
    content: Option<Level>,
    reference: Option<Level>,
    origin: Origin,
    complete: bool,
    conflict: bool,
    combined_risk: bool,
    applicable: Option<Level>,
    allow_up: bool,
    allow_down: bool,
    public_scope_checked: bool,
    residual_checked: bool,
    evidence_id: Option<String>,
}
fn decide(q: &Request) -> Value {
    let mut proposal = None;
    let has_proof = q
        .evidence_id
        .as_deref()
        .is_some_and(|s| !s.trim().is_empty());
    let status = if q.agency != "우정사업본부" {
        return invalid();
    } else if !q.complete || q.content.is_none() {
        "INCOMPLETE"
    } else if q.conflict {
        "CONFLICT"
    } else if q.combined_risk {
        "CHECK_COMBINATION"
    } else if q.origin != Origin::Exercise || q.reference.is_none() {
        "NO_CONFIRMED_REFERENCE"
    } else {
        let r = q.reference.unwrap();
        let content = q.content.unwrap();
        // supplied by a separate scenario fixture, never computed from a retrieved article number
        match q.applicable {
            Some(_) if !has_proof => "MISSING_BASIS",
            Some(v) if v < content => "CONTRADICTORY_PROTECTION",
            Some(v) if v > r && q.allow_up => {
                proposal = Some(v);
                "CHECK_UP"
            }
            Some(v) if v > r => "UNLISTED_RISK",
            Some(v) if v < r && q.allow_down && q.public_scope_checked && q.residual_checked => {
                proposal = Some(v);
                "CHECK_DOWN"
            }
            Some(v) if v < r => "DOWN_NOT_SUPPORTED",
            Some(v) => {
                proposal = Some(v);
                "KEEP"
            }
            None if content > r => "UNRESOLVED_RISK",
            None if q.residual_checked && has_proof => {
                proposal = Some(r);
                "KEEP"
            }
            None => "CHECK_CONDITIONS",
        }
    };
    let stable = status == "KEEP";
    json!({"content":q.content,"reference":q.reference,"proposal":proposal,"status":status,
    "confirmed_grade":null,"authority":"AGENCY","advisory_only":true,
    "storage":if stable{"CHECK_ZONE"}else{"REVIEW"},
    "transfer":"DENY_PENDING_AUTHORITY","record":q.evidence_id})
}
fn invalid() -> Value {
    json!({"status":"REJECTED","confirmed_grade":null,"storage":"REVIEW","transfer":"DENY_PENDING_AUTHORITY"})
}
fn main() {
    for line in io::stdin().lock().lines().map_while(Result::ok) {
        println!(
            "{}",
            serde_json::from_str::<Request>(&line)
                .map(|q| decide(&q))
                .unwrap_or_else(|_| invalid())
        );
    }
}
#[cfg(test)]
mod checks {
    use super::*;
    use Level::*;
    fn base() -> Request {
        Request {
            agency: "우정사업본부".into(),
            content: Some(O),
            reference: Some(S),
            origin: Origin::Exercise,
            complete: true,
            conflict: false,
            combined_risk: false,
            applicable: None,
            allow_up: true,
            allow_down: true,
            public_scope_checked: false,
            residual_checked: false,
            evidence_id: Some("fixture".into()),
        }
    }
    #[test]
    fn absence_is_not_public() {
        let mut x = base();
        assert_eq!(decide(&x)["status"], "CHECK_CONDITIONS");
        x.residual_checked = true;
        assert_eq!(decide(&x)["proposal"], "S");
    }
    #[test]
    fn both_directions() {
        let mut x = base();
        x.applicable = Some(C);
        assert_eq!(decide(&x)["status"], "CHECK_UP");
        x.applicable = Some(O);
        assert_eq!(decide(&x)["status"], "DOWN_NOT_SUPPORTED");
        x.public_scope_checked = true;
        x.residual_checked = true;
        assert_eq!(decide(&x)["status"], "CHECK_DOWN");
        x.content = Some(S);
        assert_eq!(decide(&x)["status"], "CONTRADICTORY_PROTECTION");
    }
    #[test]
    fn unsigned() {
        let mut x = base();
        x.origin = Origin::Inferred;
        assert_eq!(decide(&x)["status"], "NO_CONFIRMED_REFERENCE");
        x.origin = Origin::Exercise;
        x.evidence_id = None;
        x.applicable = Some(C);
        assert_eq!(decide(&x)["status"], "MISSING_BASIS");
    }
    #[test]
    fn never_release() {
        for a in [S, C, O] {
            for b in [S, C, O] {
                let mut q = base();
                q.reference = Some(a);
                q.content = Some(b);
                for c in [None, Some(O), Some(S), Some(C)] {
                    q.applicable = c;
                    let v = decide(&q);
                    if !matches!(
                        v["status"].as_str(),
                        Some("KEEP" | "CHECK_UP" | "CHECK_DOWN")
                    ) {
                        assert!(v["proposal"].is_null());
                    }
                    assert!(v["confirmed_grade"].is_null());
                    assert_eq!(v["transfer"], "DENY_PENDING_AUTHORITY");
                }
            }
        }
    }
    #[test]
    fn fail_closed() {
        let mut q = base();
        q.complete = false;
        assert!(decide(&q)["proposal"].is_null());
        q.agency.clear();
        assert_eq!(decide(&q), invalid());
    }
}
