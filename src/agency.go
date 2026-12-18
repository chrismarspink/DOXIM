package main

// These are policy bands, not a statutory mapping. A site profile is optional.
// A match may veto an automatic grade, never grant disclosure.
func (d *Decision) guardAgency(f *Facts) {
	if !f.localC && !f.localS {
		return
	}
	d.safeProof = false
	d.trialOK = false
	d.openVeto = true
	if (!f.localC && d.Candidate != "O") || (!f.localS && d.Disposition == "C") {
		return
	}
	d.nominate("REVIEW")
	d.settle("REVIEW")
	d.HoldReason = "agency_scope"
	d.highConcern = true
	d.deferPossible = false
	d.OpenEvidence = ""
	d.Explanation = append(d.Explanation, "기관별 보호 근거가 있으나 적용 범위가 확정되지 않음 · 부서 및 업무 확인 필요")
}
