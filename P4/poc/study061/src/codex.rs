// Protection takes precedence over a weak match. A competing, positive O signal
// can resolve disagreement, but cannot erase agreement on protection.
// A label inferred from retrieval is never proof that a rule applies.
pub fn choose(s: &Signals) -> Pick {
    use Basis::*;
    use Grade::*;
    let head = if s.tier >= 0.0 { C } else { S };
    let old_protect = matches!(s.old, C|S);
    let new_protect = s.protection >= 0.0;
    let [subject,detail,state] = s.nli;
    if s.nli == *b"EEE" {
        return Pick {grade:s.rule,basis:RuleSupported};
    }
    let content = detail == b'E';
    let pair = content && (subject==b'E'||state==b'E');
    let open = s.open>0.0 && !content && s.ceiling==O && !s.caution;
    if !old_protect && !new_protect {
        if pair || s.caution {return Pick{grade:Review,basis:Conflict};}
        return Pick{grade:O,basis:if open {OpenContrast} else {Model}};
    }
    if old_protect!=new_protect && open {
        return Pick{grade:O,basis:OpenContrast};
    }
    // If the document heads agree and the criterion is unsupported,
    // retain the document tier. Otherwise use rank as a tier proposal only.
    let grade = if s.old==head && !pair {head} else {s.rule};
    Pick{grade,basis:Model}
}