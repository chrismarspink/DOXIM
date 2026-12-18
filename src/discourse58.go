package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// The table contains document-family votes computed from the training partition.
// Words alone are never a release credential or a reason to relax a hard finding.
//
//go:embed lex58.tsv
var register58 string
var weights58 = func() map[string]int {
	m := make(map[string]int)
	for _, line := range strings.Split(strings.TrimSpace(register58), "\n") {
		a, b, ok := strings.Cut(line, "\t")
		if !ok || a == "" || m[a] != 0 || b != "1" && b != "-1" {
			panic("invalid publication register")
		}
		m[a] = 1
		if b == "-1" {
			m[a] = -1
		}
	}
	return m
}()

type general58 struct {
	n, reach int
	kind     string
}

var (
	korean58      = regexp.MustCompile("^[가-힣 ,·.\\t\\r\\n]+$")
	intent58      = regexp.MustCompile("^[가-힣]+(을|를|기)$")
	affirmative58 = regexp.MustCompile("(합니다|습니다|됩니다|입니다|드립니다|랍니다|바랍니다|겠습니다|있습니다|십시오|드립니다|하였습니다|하겠습니다)$")
	channel58     = regexp.MustCompile("누리집|홈페이지|홈페이지의|게시판|안내소|포털|공공데이터|국민여러분|시민여러분|국민에게|누구나|일반인|대국민")
	access58      = regexp.MustCompile("확인하|확인할|확인해|참고하|참조하|열람하|열람할|찾아보|자세한|이용하|알려드|상시공개|공개하|공개됩|공개되|공표하|다운로드|안내합|안내드|게재하")
	generalAct58  = regexp.MustCompile("통계|현황|운영|관리|강화|시행|정책|사업|실시|제도|활동|자료|지침|안내|지원|제공|확인|신청|참고|이용|참조|참여|시민|국민|목적|표준|절차|기준|추진|서비스|협력|보호|예방|정기|계획|공개|안전|문의|개선|이해|공지|기대|알려|시책")
	caution58     = regexp.MustCompile("별첨|붙임|첨부|부록|별지|참고문서|별도자료|제목|별표|추가문서|본문외|아직|정정|오보|번복|허위|부인|허구|위장|수정중|가정|예시|연습|일부|제외|열람대상|승인|보류|잠정|예정|결정전|이전까지|비공|대상자|개인별|거래처|의뢰인|신청인|환자|입원|병동|진료|보호자|납부자|평가자|대출|가격|매입|평가점|신원|보복|비상구|무인|당직|순찰|공백|배치|관제|사각|중단|차단|중지|빈틈|우회|경비|근무조|출입|정찰|비밀번호|보안키|취약|허점|경계|기밀|계정|거처|머무|은신|피신|숨어|숨은|범인|의혹|미정|철회|미결|예비|미확|무단|대외|검토중|내부|하지않|안된|않습|금지|한정|미공|미발|공표전|제한|삭제|누락|지급액|연봉|구매|협상|한도|견적|개별|협의중|억[원여]|만원|천원|한명|인당|인별|상세주소|동호수|진단명|일시적|원으로|씨[가의는를]|[가-힣]번은")
)

func purpose58(s string) bool {
	words := strings.Fields(s)
	n := 0
	for i, w := range words {
		if strings.Contains(w, "위해") {
			if i == 0 || i == len(words)-1 || !intent58.MatchString(words[i-1]) || w != "위해" && w != "위해서" && w != "위해서는" {
				return false
			}
			n++
		}
		if strings.Contains(w, "공정") && w != "공정한" && w != "공정하게" && w != "공정성을" && w != "공정성" && w != "공정하고" {
			return false
		}
	}
	return n == strings.Count(fold(s), "위해")
}
func vocabulary58(s string) (int, int) {
	pos, neg := 0, 0
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return r < '가' || r > '힣' }) {
		if len(w) < 6 || seen[w] {
			continue
		}
		seen[w] = true
		v := weights58[w]
		if v == 0 {
			v = weights58[w[:6]]
		}
		if v > 0 {
			pos++
		} else if v < 0 {
			neg++
		}
	}
	return pos, neg
}

// Only resolve the grammatical senses in the positive, fully accounted passage.
// A matched protective rule, disagreement, actual harm signal, or any other sense remains a veto.
func softOnly58(text string) bool { return softBoundary58(text, text) }
func softBoundary58(text, scope string) bool {
	s := fold(text)
	if limited58(scope) || !purpose58(text) || caution58.MatchString(fold(scope)) || strings.Contains(s, "위해성") || strings.Contains(s, "위해요인") {
		return false
	}
	m := find(s)
	if m.has("criminal", "state", "protected", "privateData", "personRisk", "evidence", "hinder", "$incident", "$justice", "$vital", "$secret", "$expiry", "future", "%deny", "%specific", "$tainted", "$disagree") || m.has("asset") && m.has("pending") {
		return false
	}
	for _, u := range m["threat"] {
		if u.word != "위해" {
			return false
		}
	}
	for _, u := range m["secretValue"] {
		if u.word != "공정" {
			return false
		}
	}
	return true
}
func explainGeneral58(text string) (g general58) {
	if len(text) > 4096 || !utf8.ValidString(text) || !korean58.MatchString(text) || !softOnly58(text) {
		return general58{}
	}
	for _, line := range strings.Split(strings.TrimSpace(text), ".") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		s := fold(t)
		if len(s) < 21 || len(s) > 360 || !affirmative58.MatchString(s) || !generalAct58.MatchString(s) {
			return general58{}
		}
		if strings.ContainsAny(t, "\r\n") {
			return general58{}
		}
		p, n := vocabulary58(t)
		if p-2*n < 2 {
			return general58{}
		}
		g.n++
		if channel58.MatchString(s) && access58.MatchString(s) {
			g.reach = g.n
		}
	}
	if g.n < 2 || g.reach == 0 {
		return general58{}
	}
	g.kind = "general_information"
	return g
}
func (d *Decision) generalNotice58(f *Facts, a *batchState, c *Coverage, doc []Unit) {
	if d.Disposition != "REVIEW" || d.Candidate != "REVIEW" || d.HoldReason != "evidence" && d.HoldReason != "publication_conflict" || d.protectionPeak != "" || d.openVeto || d.highConcern || d.contextType != "" || d.PublicationGap != nil {
		return
	}
	if len(doc) != 1 || c.Units != 1 || c.Read != c.Units || c.Windows != 1 || c.OCR != 0 || c.Decoded != 0 || c.Text <= 0 || c.Text != c.Scanned || c.Text != len(doc[0].text) || c.Format != "text" && c.Format != "jsonl" || !c.SourceComplete || !c.RulesComplete || !c.ModelComplete || !c.NERComplete || c.Exclusion != nil || c.Uncertain > 0 || c.rasterProblem() || agency != "" || baseDiagnostic || aiMode != "full" || mode != "all" {
		return
	}
	if a.miss || a.unknown || a.hit || a.weak || a.anyC || a.anyS || !a.anyO || !a.allDualO || a.bestO < .9 || a.kel.Grade != "O" || a.strongest != "O" {
		return
	}
	if f.block || f.C || f.S || f.localC || f.localS || f.criticalHint || f.pendingDetail || f.uncertain || f.conflict || f.publication.personal || f.publication.veto || d.support.Market || d.support.Internal || d.support.Contact || d.support.Attachment || d.support.Conflict || len(d.Impact) > 0 {
		return
	}
	q := f.flags
	if q.phone || q.cCue || q.sCue || q.cProof || q.sProof || q.attached || q.dirty || q.revoked || q.objection || q.rel.critical() || q.rel.caution || q.rel.market || q.rel.deal || q.rel.person || q.rel.context || q.rel.valueCue {
		return
	}
	r, z := f.scope, f.impact
	if r.uncoveredSections() || r.caution || r.commercial || r.statute || r.security || r.protected || r.regulated || r.catalog || r.person || r.restricted || z.sensitive || z.disallow || z.reference || z.critical || len(z.Items) > 0 {
		return
	}
	for id := range f.seen {
		if id != "PUBLIC" {
			return
		}
	}
	g := explainGeneral58(doc[0].text)
	if g.kind == "" {
		return
	}
	d.nominate("O")
	if d.Candidate != "O" {
		return
	}
	// Content only. No direct export or signed scanner release. The upper pass still has veto authority.
	d.safeProof = false
	d.trialOK = false
	d.HoldReason = "public_source"
	d.OpenEvidence = g.kind
	d.publicBasis = fmt.Sprintf("일반 안내 %d문장 검사 · %d번째 문장에서 열람 경로와 안내 동작 연결 · 실제 공개·승인 별도 검증", g.n, g.reach)
	d.Explanation = append(d.Explanation, d.publicBasis)
}
