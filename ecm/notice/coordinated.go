package notice

import (
	"regexp"
	"strings"
)

// For a single completed utterance, account for every token, including the
// coordinated access predicate. No free slot can hold a second named object,
// an exception, an approval claim, a qualification or a restricted audience.
var (
	postSubject    = regexp.MustCompile("^(시청|도청|구청|군청|주민센터|행정복지센터|교육청)(복지|민원|문화|환경|행정|교육|청년|체육|관광|주택|교통|보건|생활지원|정보화)(과|국|실|팀)(은|는|이|가)")
	postProcess    = regexp.MustCompile("^(기초생활|생계|긴급|의료|주거|교육|장애인|아동|한부모|가족|청년|노인|출산|보육|돌봄|사회|재난|교통|취업|자립|취약계층)?(수급|보장|복지|지원|보조|급여|장려|서비스|수당|바우처|지원금|급여지원|보조금|이용권|장학금)(서비스|제도|사업|지원|신청|수급)?(신청|등록|접수|참여|이용|신고|발급|예약|수강|선정)(안내|방법|기간|일정|절차|요건|구비서류|제출서류|서류목록)$")
	postAttributes = regexp.MustCompile("(과|와|및|·)(신청|이용|접수|예약|참여|수강|발급|선정|제출|구비)?(기간|절차|요건|방법|서류목록|일정|서류안내|시간|기한|서류)$")
	readTail       = regexp.MustCompile("^(전문을|전문|전체를|모두)?(게시|게재|고시|공고|공지|수록|공표|공개)(하여|해|했고|하였고|했으며|하였으며|하고)(누구나|시민누구나|주민누구나|국민누구나|모든시민이|모든주민이|국민모두가|일반인도)(상시|직접|쉽게|무료로|자유롭게|언제든지)?(열람할|확인할|조회할|내려받을|읽을|볼|이용할|검색할)수있도록(했|하였|공개했|공개하였|했습니|하였습니|공개했습니|공개하였습니)다$")
)

func releaseSubject(s string) bool {
	if terms.Object[s] != "" || ServiceObject(s) || postProcess.MatchString(s) {
		return true
	}
	return false
}

func CompleteService(raw string) bool {
	if len(raw) > 1024 {
		return false
	}
	s := strings.Trim(raw, " ")
	if strings.HasSuffix(s, ".") {
		s = strings.TrimSuffix(s, ".")
	} else {
		s = strings.TrimSuffix(s, "。")
	}
	for _, r := range s {
		if r != ' ' && r != '·' && (r < '가' || r > '힣') {
			return false
		}
	}
	s = strings.ReplaceAll(s, " ", "")
	body := postSubject.ReplaceAllString(s, "")
	if body == s {
		if _, t := source(s); t != "" {
			body = t
		} else {
			return false
		}
	}
	for i, r := range body {
		if r != '을' && r != '를' {
			continue
		}
		obj := postAttributes.ReplaceAllString(body[:i], "")
		if !releaseSubject(obj) {
			continue
		}
		channel, tail := take(body[i+len("을"):], terms.Channel, "에")
		if channel != "" && readTail.MatchString(tail) {
			return true
		}
	}
	return false
}
