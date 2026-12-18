package guard

import "regexp"

// Protect custody only. A quoted, disputed, expired or unauthenticated
// restriction is still a reason to check scope. It does not prove a C grade.
// The two concepts may span separate layout units. The record contains only
// positions, not names, amounts, citations or surrounding text.
type CustodyEvidence struct {
	Denied      int `json:"denial_unit,omitempty"`
	Authority   int `json:"authority_unit,omitempty"`
	Restriction int `json:"restriction_unit,omitempty"`
}

var authoritySource = regexp.MustCompile("법률|법령|법규|법원|재판부|가처분|조례|시행령|시행규칙|훈령|예규|내규|규칙|규정|지침|준칙|수칙|세칙|협정|협약|명령|서약|제[0-9]{1,4}조")
var disseminationLimit = regexp.MustCompile("(?:공개|공표|게시|제공|전파|열람|배포|유출|반출|발표|전송|유통|공유|누설|공시|발송|복제|접근|유포|게재|전달)(?:을|를|이|가|은|는|의|에대해|에대한)?(?:당분간|원칙적으로|일절|엄격히|전면|현재|일체|잠정|절대|임시로|영구히|한시적으로|기한없이|계속|[0-9년월일./-]{4,14}까지){0,3}(?:금지|제한|불가|차단|할수없|해서는안|하여서는안|하지못|하지않도록|하지말|허용하지않|불허)|비밀(?:의)?(?:유지|엄수|보호)의?의무|비공개의?의무")

func (p *Proof) observeCustody(s string) {
	if p.Custody.Denied == 0 && negativeDuty.MatchString(s) {
		p.Custody.Denied = p.Units
	}
	if p.Custody.Authority == 0 && authoritySource.MatchString(s) {
		p.Custody.Authority = p.Units
	}
	if p.Custody.Restriction == 0 && disseminationLimit.MatchString(s) {
		p.Custody.Restriction = p.Units
	}
}
func (p *Proof) CustodyPending() bool {
	return p != nil && p.Custody.Authority > 0 && p.Custody.Restriction > 0
}
func (p *Proof) validCustody() bool {
	a, b := p.Custody.Authority, p.Custody.Restriction
	return p.Custody.Denied >= 0 && p.Custody.Denied <= p.Units && a >= 0 && b >= 0 && a <= p.Units && b <= p.Units
}

// A denial in the text is not external clearance. For an operator, record
// a separate clue about the scope of the restriction, never clear it.
var negativeDuty = regexp.MustCompile("(?:공표|배포|공개|전달|반출|전송|열람|제공|누설|유출|게재)(?:의|가|를|을)?(?:제한|금지)(?:명령|의무|규정|조치|지시|결정|요건|조건|사유)(?:이|가|은|는|도)?(?:별도로|더이상|현재|별도)?(?:존재하지않|적용되지않|적용하지않|부과되지않|없습니다|없다|없음|해제되|철회되|만료되|내려지지않)")
