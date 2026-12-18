package main

import (
	"doxim.local/ecm/notice"
	"fmt"
	"regexp"
	"strings"
)

// Only fill an empty content assessment after a complete scan. A firm
// protection or an unresolved conflict always prevails. No transfer grant.
func (d *Decision) civicNotice(f *Facts, a *batchState, c *Coverage, doc []Unit) {
	if d.Candidate != "REVIEW" || d.Disposition != "REVIEW" || d.HoldReason != "evidence" && d.HoldReason != "publication_conflict" || d.openVeto || d.protectionPeak != "" || d.highConcern || d.contextType != "" || d.PublicationGap != nil {
		return
	}
	if len(doc) != 1 || c.Units != 1 || c.Read != c.Units || c.Windows != 1 || c.OCR != 0 || c.Decoded != 0 || c.Text <= 0 || c.Scanned != c.Text || len(doc[0].text) != c.Text || c.Format != "text" && c.Format != "jsonl" || !c.SourceComplete || !c.ModelComplete || !c.RulesComplete || !c.NERComplete || c.Exclusion != nil || c.Uncertain > 0 || c.rasterProblem() || agency != "" || baseDiagnostic || aiMode != "full" || mode != "all" {
		return
	}
	if a.miss || a.unknown || a.hit || a.weak || a.anyC || a.anyS || !a.anyO || !a.allDualO || a.bestO < .95 || a.kel.Grade != "O" || a.strongest != "O" {
		return
	}
	if f.C || f.S || f.localC || f.localS || f.block || f.criticalHint || f.conflict || f.uncertain || f.pendingDetail || f.publication.veto || f.publication.personal || len(d.Impact) > 0 {
		return
	}
	x := d.support
	if x.GuardC || x.GuardS || x.Multi || x.Weak || x.PII || x.Unknown || x.Market || x.Internal || x.Conflict || x.Contact || x.Attachment {
		return
	}
	q := f.flags
	if q.cCue || q.sCue || q.cProof || q.sProof || q.phone || q.attached || q.dirty || q.revoked || q.objection || q.rel.critical() || q.rel.market || q.rel.deal || q.rel.person || q.rel.valueCue {
		return
	}
	if r := f.scope; r.uncoveredSections() || r.security || r.person || r.commercial || r.protected || r.restricted || r.regulated {
		return
	}
	if z := f.impact; z.sensitive || z.critical || z.disallow || len(z.Items) > 0 {
		return
	}
	for k := range f.seen {
		if k != "PUBLIC" {
			return
		}
	}
	t := doc[0].text
	if !civicSense(t) {
		return
	}
	g, ok := notice.Civic(t)
	if !ok {
		if !notice.WholeService(t) {
			return
		}
		g.Kind = "clause_service"
	}
	d.nominate("O")
	if d.Candidate != "O" {
		return
	}
	d.safeProof = false
	d.trialOK = false
	d.OpenEvidence = g.Kind
	d.HoldReason = "public_source"
	d.publicBasis = fmt.Sprintf("공공 서비스 안내 %d문장 모두 검사 · %d번째 문장에 독자·기관과 안내 대상 및 행위 확인 · 공개 사실과 전송 승인 별도 확인", g.Sentences, g.Anchor)
	if g.Kind == "clause_service" {
		d.publicBasis = "안내 대상과 행위 확인 · 문장과 쉼표 구간별 안내 근거 대조 · 실제 공개 및 전송 승인 별도 확인"
	}
	d.Explanation = append(d.Explanation, d.publicBasis)
}

// Only the soft word-sense pass sees this view. The rule scan, actor/evidence
// links, model and post-checks always inspect the unmodified document.
var civicCompound = regexp.MustCompile("한 +(정보|정책|정기|정부|정상|정확|정도|정비|정의|정산|정리|정당)")
var civicScale = regexp.MustCompile("취약(계층|가구|아동)")
var civicProfessional = regexp.MustCompile("전문(가|성|인력|지식)")

func civicSense(t string) bool { return softBoundary58(t, civicWords(t)) }
func civicWords(t string) string {
	t = civicCompound.ReplaceAllString(t, "한x$1")
	t = civicScale.ReplaceAllString(t, "복지$1")
	return civicProfessional.ReplaceAllString(t, "숙련$1")
}

// Each publication verb is accounted for in its own sentence. Conjunctions
// also need a matching statement of present access.
var currentRelease = regexp.MustCompile("^(?:하고있습니다|하고있다|합니다|됩니다|했습니다|하였습니다|되었습니다|됐습니다|되고있습니다|되어있습니다|(?:가|를)?(?:이미)?완료(?:했습니다|하였습니다|되었습니다|된상태입니다))$")
var concurrentAccess = regexp.MustCompile("^(?:되며|하고있으며|되어있으며|되었으며|하였으며)(?:누구나|국민|일반|주민|시민|모든|홈페이지|누리집)[가-힣]{0,38}(?:확인|열람|이용|다운로드)(?:할수있습니다|가능합니다|하실수있습니다)$")
var unfinishedCivic = regexp.MustCompile("계획|예정|준비|검토|단계|예상|추진중|공개전|목표|지연|불명|중단|오보|않|만약|것이|것으|경우|예외|선별|가능성|동의|해당자|일정부분|대상으로만|까지|거짓|예고|조건|원칙|필요|철회|정정|보류|적이없|일부|보안|제한|미공개|거짓|라는주장|한다고|척하|사칭")

func currentCivicUse(text string) bool {
	if unfinishedCivic.MatchString(fold(text)) {
		return false
	}
	found := false
	for _, cl := range strings.Split(text, ".") {
		t := fold(cl)
		for _, loc := range actionWord.FindAllStringIndex(t, -1) {
			tail := t[loc[1]:]
			if tail == "" || !strings.ContainsRune("하할되될시켰해했합됩됐가를", []rune(tail)[0]) {
				continue
			}
			if !(currentRelease.MatchString(tail) || concurrentAccess.MatchString(tail)) || !generalAct58.MatchString(t[:loc[0]]) {
				return false
			}
			found = true
		}
	}
	return found
}
