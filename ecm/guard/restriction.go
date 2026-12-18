package guard

// Shared by the standalone scanner and ECM. Call Consistent first.
// A risk hint can stop O but by itself cannot establish C or S.
func (e *Proof) RestrictsOpen() bool {
	return e == nil || e.CustodyPending() || e.Assertion != nil || e.PotentialHarm() || e.Ambiguous || e.Hint != "" || e.Grade != "" || e.HighRisk
}
