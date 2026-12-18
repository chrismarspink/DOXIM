package content

// Decide from observable evidence only. A recommendation is not a grant.
// Weak lexical matches do not by themselves establish disclosure restrictions.
func choose(x Evidence) string {
	if !x.Complete {
		return ""
	}
	if x.Restricted || x.HardC {
		return "C"
	}
	if x.Ambiguous || x.Conflict {
		return ""
	}
	if x.Specific || x.HardS || x.Private {
		if x.Model == "C" && x.CueC && x.Ko == "C" {
			return ""
		}
		return "S"
	}
	if x.Base == "C" || x.Base == "S" {
		return x.Base
	}
	if x.Mixed || x.Unknown || x.Weak || x.Objection {
		return ""
	}
	if x.Model == "C" && x.Ko == "C" && x.CueC {
		return "C"
	}
	if x.Model == "S" && x.Ko == "S" && x.CueS && !x.CueC {
		return "S"
	}
	if x.Model == "O" && x.Ko == "O" && x.DualO && x.Guide && !x.Block && !x.CueC && !x.CueS {
		return "O"
	}
	return ""
}
