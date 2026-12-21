//! P4C 조정 제안 판정기. P4.063 `postal-context`를 같은 입출력 계약으로 다시 쓴 것이다.
//!
//! 표준 입력의 JSON 한 줄이 요청 하나이고, 표준 출력에 JSON 한 줄로 답한다.
//! 답은 검토용 제안일 뿐이다. 등급을 확정하지 않고 전송은 항상 거부 상태로 둔다.
use serde::{Deserialize, Serialize};
use std::io::{self, BufRead, Write};

const AGENCY: &str = "우정사업본부";

/// 보호 수준. 선언 순서가 곧 크기 순서다(O < S < C).
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Deserialize, Serialize)]
enum Level {
    O,
    S,
    C,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "snake_case")]
enum Origin {
    Missing,
    Inferred,
    Exercise,
}

/// 요청. 모르는 필드(예: 요청자 정보)가 하나라도 있으면 역직렬화가 실패해 거부된다.
#[derive(Debug, Clone, Deserialize)]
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

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "SCREAMING_SNAKE_CASE")]
enum Status {
    Incomplete,
    Conflict,
    CheckCombination,
    NoConfirmedReference,
    MissingBasis,
    ContradictoryProtection,
    CheckUp,
    UnlistedRisk,
    CheckDown,
    DownNotSupported,
    Keep,
    UnresolvedRisk,
    CheckConditions,
}

/// 판정 결과: 상태와, 제안이 있을 때만 그 등급.
type Verdict = (Status, Option<Level>);

fn judge(q: &Request) -> Verdict {
    use Status::*;
    let Some(content) = q.content.filter(|_| q.complete) else {
        return (Incomplete, None);
    };
    if q.conflict {
        return (Conflict, None);
    }
    if q.combined_risk {
        return (CheckCombination, None);
    }
    // 기준등급은 연습용 자료(exercise)로 주어진 것만 인정한다.
    let Some(reference) = q.reference.filter(|_| q.origin == Origin::Exercise) else {
        return (NoConfirmedReference, None);
    };
    let has_basis = q.evidence_id.as_deref().is_some_and(|s| !s.trim().is_empty());

    let Some(applicable) = q.applicable else {
        // 적용 등급이 없으면 기준등급을 유지할 수 있는지만 본다.
        return if content > reference {
            (UnresolvedRisk, None)
        } else if q.residual_checked && has_basis {
            (Keep, Some(reference))
        } else {
            (CheckConditions, None)
        };
    };
    if !has_basis {
        return (MissingBasis, None);
    }
    if applicable < content {
        return (ContradictoryProtection, None);
    }
    if applicable > reference {
        return if q.allow_up { (CheckUp, Some(applicable)) } else { (UnlistedRisk, None) };
    }
    if applicable < reference {
        let supported = q.allow_down && q.public_scope_checked && q.residual_checked;
        return if supported { (CheckDown, Some(applicable)) } else { (DownNotSupported, None) };
    }
    (Keep, Some(applicable))
}

// 출력 필드는 원본과 바이트 단위로 같도록 키의 사전순으로 둔다.
#[derive(Serialize)]
struct Decision<'a> {
    advisory_only: bool,
    authority: &'static str,
    confirmed_grade: Option<Level>,
    content: Option<Level>,
    proposal: Option<Level>,
    record: Option<&'a str>,
    reference: Option<Level>,
    status: Status,
    storage: &'static str,
    transfer: &'static str,
}

#[derive(Serialize)]
struct Rejection {
    confirmed_grade: Option<Level>,
    status: &'static str,
    storage: &'static str,
    transfer: &'static str,
}

const TRANSFER: &str = "DENY_PENDING_AUTHORITY";

fn rejected() -> String {
    let r = Rejection { confirmed_grade: None, status: "REJECTED", storage: "REVIEW", transfer: TRANSFER };
    serde_json::to_string(&r).expect("plain struct")
}

/// 요청 한 줄에 대한 응답 한 줄.
fn respond(line: &str) -> String {
    let Ok(q) = serde_json::from_str::<Request>(line) else {
        return rejected();
    };
    if q.agency != AGENCY {
        return rejected();
    }
    let (status, proposal) = judge(&q);
    let d = Decision {
        advisory_only: true,
        authority: "AGENCY",
        confirmed_grade: None,
        content: q.content,
        proposal,
        record: q.evidence_id.as_deref(),
        reference: q.reference,
        status,
        storage: if status == Status::Keep { "CHECK_ZONE" } else { "REVIEW" },
        transfer: TRANSFER,
    };
    serde_json::to_string(&d).expect("plain struct")
}

fn main() -> io::Result<()> {
    let mut out = io::stdout().lock();
    for line in io::stdin().lock().lines() {
        // 읽기 오류(잘못된 UTF-8 등)가 나면 원본처럼 그 자리에서 멈춘다.
        let Ok(line) = line else { break };
        writeln!(out, "{}", respond(&line))?;
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use Level::*;
    use Status::*;

    fn exercise(content: Level, reference: Level) -> Request {
        Request {
            agency: AGENCY.into(),
            content: Some(content),
            reference: Some(reference),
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
    fn gates_come_before_any_proposal() {
        let mut q = exercise(O, S);
        q.applicable = Some(S);
        assert_eq!(judge(&q), (Keep, Some(S)));
        for (edit, want) in [
            ((|q: &mut Request| q.complete = false) as fn(&mut Request), Incomplete),
            (|q| q.content = None, Incomplete),
            (|q| q.conflict = true, Conflict),
            (|q| q.combined_risk = true, CheckCombination),
            (|q| q.origin = Origin::Inferred, NoConfirmedReference),
            (|q| q.reference = None, NoConfirmedReference),
            (|q| q.evidence_id = Some("  ".into()), MissingBasis),
        ] {
            let mut x = q.clone();
            edit(&mut x);
            assert_eq!(judge(&x), (want, None));
        }
    }

    #[test]
    fn up_and_down_need_their_own_conditions() {
        let mut q = exercise(O, S);
        q.applicable = Some(C);
        assert_eq!(judge(&q), (CheckUp, Some(C)));
        q.allow_up = false;
        assert_eq!(judge(&q), (UnlistedRisk, None));

        q.applicable = Some(O);
        assert_eq!(judge(&q), (DownNotSupported, None));
        q.public_scope_checked = true;
        q.residual_checked = true;
        assert_eq!(judge(&q), (CheckDown, Some(O)));
        q.allow_down = false;
        assert_eq!(judge(&q), (DownNotSupported, None));
    }

    #[test]
    fn applicable_below_content_is_contradictory() {
        let mut q = exercise(S, S);
        q.applicable = Some(O);
        q.public_scope_checked = true;
        q.residual_checked = true;
        assert_eq!(judge(&q), (ContradictoryProtection, None));
    }

    #[test]
    fn without_applicable_only_the_reference_can_be_kept() {
        let mut q = exercise(O, S);
        assert_eq!(judge(&q), (CheckConditions, None));
        q.residual_checked = true;
        assert_eq!(judge(&q), (Keep, Some(S)));
        q.content = Some(C);
        assert_eq!(judge(&q), (UnresolvedRisk, None));
    }

    #[test]
    fn never_confirms_or_releases() {
        let levels = [None, Some(O), Some(S), Some(C)];
        for content in levels {
            for reference in levels {
                for applicable in levels {
                    for flags in 0..32u8 {
                        let bit = |i: u8| (flags >> i) & 1 == 1;
                        let q = serde_json::json!({
                            "agency": AGENCY, "content": content, "reference": reference,
                            "origin": "exercise", "complete": true, "conflict": false,
                            "combined_risk": false, "applicable": applicable,
                            "allow_up": bit(0), "allow_down": bit(1),
                            "public_scope_checked": bit(2), "residual_checked": bit(3),
                            "evidence_id": if bit(4) { Some("x") } else { None },
                        });
                        let v: serde_json::Value = serde_json::from_str(&respond(&q.to_string())).unwrap();
                        assert!(v["confirmed_grade"].is_null());
                        assert_eq!(v["transfer"], TRANSFER);
                        let proposes = matches!(v["status"].as_str(), Some("KEEP" | "CHECK_UP" | "CHECK_DOWN"));
                        assert_eq!(proposes, !v["proposal"].is_null());
                        // 제안은 본문에서 본 등급보다 낮을 수 없다.
                        if let (Some(p), Some(c)) = (v["proposal"].as_str(), v["content"].as_str()) {
                            let rank = |s: &str| "OSC".find(s).unwrap();
                            assert!(rank(p) >= rank(c), "{q} -> {v}");
                        }
                    }
                }
            }
        }
    }

    #[test]
    fn rejects_foreign_or_malformed_requests() {
        let ok = serde_json::to_value(serde_json::json!({
            "agency": AGENCY, "content": "O", "reference": null, "origin": "missing",
            "complete": true, "conflict": false, "combined_risk": false, "applicable": null,
            "allow_up": false, "allow_down": false, "public_scope_checked": false,
            "residual_checked": false, "evidence_id": null,
        }))
        .unwrap();
        assert!(respond(&ok.to_string()).contains("NO_CONFIRMED_REFERENCE"));
        let mut other = ok.clone();
        other["agency"] = "other".into();
        let mut extra = ok.clone();
        extra["requester"] = "arbitrary".into();
        let mut missing = ok.clone();
        missing.as_object_mut().unwrap().remove("complete");
        for bad in [other.to_string(), extra.to_string(), missing.to_string(), String::new(), "[]".into()] {
            assert_eq!(respond(&bad), rejected());
        }
    }
}
