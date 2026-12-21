// tier/floor/ceiling intentionally unused: host enforces safety bounds, tier is noise.
// Flow: protection agreement -> rule grade; disagreement -> open-contrast release or Review.
pub fn choose(s: &Signals) -> Pick {
    let old_prot = s.old != Grade::O;
    let new_prot = s.protection >= 0.0;
    if old_prot != new_prot {
        if s.open > 0.0 && !s.caution {
            return Pick { grade: Grade::O, basis: Basis::OpenContrast };
        }
        return Pick { grade: Grade::Review, basis: Basis::Conflict };
    }
    if !new_prot {
        if s.caution {
            return Pick { grade: Grade::Review, basis: Basis::Fallback };
        }
        return Pick { grade: Grade::O, basis: Basis::Model };
    }
    let basis = if s.nli == [b'E'; 3] {
        Basis::RuleSupported
    } else {
        Basis::Model
    };
    Pick { grade: s.rule, basis }
}