package guard

import "regexp"

// These coordinates are observations, not an assertion that the same
// person is involved. A document-wide conjunction cannot issue a grade.
// Retaining the first observation of each kind keeps memory constant.
type Exposure struct {
	Person  int `json:"person_clause,omitempty"`
	Locator int `json:"locator_clause,omitempty"`
	Danger  int `json:"danger_clause,omitempty"`
}

var (
	personCue  = regexp.MustCompile("(" + alternativesFor("safetyWho") + "|보호대상|지원대상자|진술인|증언자|참고인|피보호자|피신자|내부고발|공익신고|피해학생|피해아동|범죄피해|협력자|보호관|신변보호|구조대상|대상자의)")
	locatorCue = regexp.MustCompile("(" + alternativesFor("safetyPlace") + "|거주(하는|지역|구역|주소|건물)|주소지|실거주|현주소|신원|실명|등하교|출퇴근|보호처|은신|이동경로|집주소|임시거소|임시거주|피난처|피난장소|직장위치|새직장|전학한학교|입소시설|신상정보|인적사항)")
	dangerCue  = regexp.MustCompile("(" + alternativesFor("safetyHarm") + "|가해자|추적위험|접근금지|신변에위해|신체적위해|보호명령|위협전화|위해우려|신변안전|폭력피해|위해가|위해가능|위해를입|생명에위험|생명의위험|테러위험|납치|스토킹|학대피해|살인위험)")
)

func (p *Proof) observeExposure(s string) {
	if len(s) < 6 || p.PotentialHarm() {
		return
	}
	order := p.Clauses + 1
	x := &p.Exposure
	if x.Person == 0 && personCue.MatchString(s) {
		x.Person = order
	}
	if x.Locator == 0 && locatorCue.MatchString(s) {
		x.Locator = order
	}
	if x.Danger == 0 && dangerCue.MatchString(s) {
		x.Danger = order
	}
}
func (p *Proof) PotentialHarm() bool {
	return p != nil && p.Exposure.Person > 0 && p.Exposure.Locator > 0 && p.Exposure.Danger > 0
}
func (p *Proof) exposureConsistent() bool {
	for _, n := range []int{p.Exposure.Person, p.Exposure.Locator, p.Exposure.Danger} {
		if n < 0 || n > p.Clauses {
			return false
		}
	}
	return true
}
