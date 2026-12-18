// Package content makes a reproducible content estimate for a single snapshot.
// No actor, rights, approval, time or destination can be supplied here.
package content

type Evidence struct {
	Ambiguous                                                                                                                                       bool
	Ko, Model, Base                                                                                                                                 string
	Complete, HardC, HardS, CueC, CueS, Private, Risk, Block, Objection, Mixed, Public, DualO, Conflict, Weak, Unknown, Restricted, Guide, Specific bool
}
type Choice struct {
	Grade string
	Basis string
}

func Evaluate(x Evidence) Choice {
	if !x.Complete {
		return Choice{"", "INCOMPLETE_READING"}
	}
	y := choose(x)
	switch y {
	case "C":
		if x.Restricted {
			return Choice{y, "DIRECT_RESTRICTION"}
		}
		if x.HardC {
			return Choice{y, "C_EVIDENCE"}
		}
		return Choice{y, "C_CONTEXT_AND_CUE"}
	case "S":
		if x.Specific {
			return Choice{y, "PERSONAL_RECORD"}
		}
		if x.HardS || x.Private {
			return Choice{y, "S_EVIDENCE"}
		}
		return Choice{y, "S_CONTEXT_AND_CUE"}
	case "O":
		return Choice{y, "GENERAL_INFORMATION"}
	}
	if x.Mixed || x.Conflict || x.Ambiguous {
		return Choice{"", "CONFLICTING_CONTENT"}
	}
	return Choice{"", "INSUFFICIENT_CONTENT"}
}
