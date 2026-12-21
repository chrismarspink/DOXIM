// Fable: require agreement before discarding protection, separate conflicts.
// Codex: no additional C/S classifier; keep the baseline protective vote.
// The retrieved tier is never evidence on its own.
pub fn choose(s:&Signals)->Pick {
    use Grade::*;
    use Basis::*;
    if s.nli == *b"EEE" {return Pick{grade:s.rule,basis:RuleSupported};}
    let primary = s.old != O;
    let auxiliary = s.protection >= 0.0;
    if primary {return Pick{grade:s.rule,basis:Model};}
    if auxiliary {
        if s.open > 0.0 && !s.caution && !s.nli.contains(&b'E') {
            return Pick{grade:Review,basis:Conflict};
        }
        return Pick{grade:s.rule,basis:Model};
    }
    let detail = s.nli[1] == b'E' && (s.nli[0] == b'E' || s.nli[2] == b'E');
    if detail || s.caution {return Pick{grade:Review,basis:Conflict};}
    Pick{grade:O,basis:Model}
}