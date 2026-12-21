// The original protective proposal cannot be cleared by a second classifier.
// The retrieved tier is a recommendation. Corroboration is a separate state.
pub fn choose(s:&Signals)->Pick {
    use Grade::*;
    use Basis::*;
    if s.old != O {return Pick{grade:s.rule,basis:Model};}
    if s.nli==*b"EEE" {return Pick{grade:s.rule,basis:RuleSupported};}
    if s.protection>=0.0 && s.open<=0.0 {return Pick{grade:s.rule,basis:Model};}
    if s.nli[1]==b'E' && (s.nli[0]==b'E'||s.nli[2]==b'E') {
        return Pick{grade:Review,basis:Conflict};
    }
    Pick{grade:O,basis:if s.open>0.0 {OpenContrast}else{Model}}
}