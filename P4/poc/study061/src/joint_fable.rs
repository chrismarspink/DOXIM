// Adopted from Codex: protected C/S grade always comes from the rank-1 criterion, never old
// (378 lesson: old kept S while retrieved C was correct); EEE is the sole RuleSupported path.
// Adopted from baseline/Fable: O release on head disagreement needs positive open contrast AND
// no detail-NLI support AND no caution; incomplete contrast keeps protection, never blanket Review.
// tier/floor/ceiling intentionally unused: tier hurt in ablation, host enforces floor/ceiling.
pub fn choose(s: &Signals) -> Pick {
    use Grade::*;
    use Basis::*;
    let old_p = s.old != O;
    let new_p = s.protection >= 0.0;
    let detail = s.nli[1] == b'E';
    let pair = detail && (s.nli[0] == b'E' || s.nli[2] == b'E');

    if !old_p && !new_p {
        // Both heads see normal text; fully entailed criterion still outranks them.
        if s.nli == *b"EEE" { return Pick { grade: s.rule, basis: RuleSupported }; }
        if pair || s.caution { return Pick { grade: Review, basis: Conflict }; }
        return Pick { grade: O, basis: if s.open > 0.0 { OpenContrast } else { Model } };
    }

    if old_p != new_p {
        if s.open > 0.0 && !detail && !s.caution {
            return Pick { grade: O, basis: OpenContrast };
        }
        if s.open > 0.0 && pair {
            // Open contrast and content entailment point opposite ways: undecidable here.
            return Pick { grade: Review, basis: Conflict };
        }
        // Contrast incomplete: fall through and retain protection.
    }

    let basis = if s.nli == *b"EEE" { RuleSupported } else { Model };
    Pick { grade: s.rule, basis }
}