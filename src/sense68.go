package main

import (
	"regexp"
	"strings"
)

var ambiguous68 = regexp.MustCompile("(다른|별개|타)(자료|문서|안내|보고|사안|해설|기록|안건).{0,32}(만|국한|한정|불분명|미확인)|공개(대상|여부|범위).{0,9}(불명|불분명|미정|불확실|미확인)")

// A method of contact is not a phone number. Never erase another cue.
// All underlying detectors still scan the original document.
var phoneAction68 = regexp.MustCompile("전화(로|를통해|또는|및|나|혹은|상으로|상담|접수|문의|신청|예약|연결|방문)")

func contactMethodOnly68(doc []Unit) bool {
	if len(doc) != 1 || len(doc[0].text) > 4096 {
		return false
	}
	text := fold(doc[0].text)
	if !strings.Contains(text, "전화") || !phoneAction68.MatchString(text) {
		return false
	}
	m := find(phoneAction68.ReplaceAllString(text, ""))
	return !m.has("identity", "$name", "$priv", "privateData", "$secretBusiness", "$stage", "secretValue")
}
