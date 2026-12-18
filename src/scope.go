package main

import (
	"doxim.local/ecm/guard"
	"regexp"
	"strings"
)

// Match different roles locally. Only the veto can propagate across the entire document.
var roles45 = guard.RoleVocabulary()

func add45(dst map[string][]string) {
	for k, v := range roles45 {
		dst["@"+k] = strings.Fields(v)
	}
}

var catalog45 = regexp.MustCompile(`(?m)^[^:：\n]{2,48}(?:팀|부|과|실|업무|정보|사항|관리|담당|사업|지원|심사|신고|등록|통보|센터)\s*[:：]`)

type evidence45 struct {
	detailBound                                                                                                bool
	notices                                                                                                    []publicRelation
	caution, commercial, restricted, person, public, protected, statute, security, regulated, catalog, unbound bool
	at                                                                                                         int
	sections                                                                                                   int
	openSections                                                                                               int
}

func (r *evidence45) observe(m Matches, skip bool, line int) {
	if len(m) == 0 {
		return
	}
	r.catalog = r.catalog || m.has("@catalog45")
	r.public = r.public || m.has("#done", "$published", "$completed", "published", "#channel", "$medium")
	if skip || m.has("@exception45", "$exceptions") {
		r.caution = true
		return
	}
	local := func(keys ...string) bool {
		for _, k := range keys {
			if len(m[k]) == 0 {
				return false
			}
		}
		return len(bind(m, keys, nil)) == len(keys)
	}
	law := local("@authority", "@obligation")
	high := local("@classified", "@classifiedDetail")
	personal := local("@safetyWho", "@safetyPlace", "@safetyHarm")
	money := local("@financeWho", "@financeVal")
	bid := local("@priceParty", "@priceDetail") || local("@priceParty", "#procurementvalue") || local("#procurementwhat", "@priceDetail")
	r.regulated = r.regulated || m.has("@regulated45") || m.has("@formal45") && m.has("privateData", "$priv", "$name")
	if !bid && !law && !high && !personal && !money {
		return
	}
	if r.at == 0 {
		r.at = line
	}
	r.statute = r.statute || law
	r.security = r.security || high
	r.protected = r.protected || personal
	r.person = r.person || money
	r.commercial = r.commercial || bid
	r.restricted = r.restricted || bid && (local("@priceParty", "@priceDetail", "@pricePhase") || local("@priceParty", "#procurementvalue", "@pricePhase") || local("#procurementwhat", "@priceDetail", "@pricePhase"))
}

// Distinct paragraphs and pages require publication evidence of their own.
func (r *evidence45) section(s string) {
	if !r.catalog && (strings.ContainsAny(s, ":：")) && catalog45.MatchString(s) {
		r.catalog = true
	}
	if r.unbound {
		return
	}
	// A visual line wrap alone cannot start a new section. Split on blank lines
	// and explicit sentence-end line breaks, including CRLF. Avoid another scan on plain single lines.
	if !strings.Contains(s, "\n") {
		return
	}
	for len(s) > 0 {
		cut := len(s)
		next := cut
		for p := 0; p < len(s); {
			off := strings.IndexByte(s[p:], '\n')
			if off < 0 {
				break
			}
			at := p + off
			line := strings.TrimSpace(s[p:at])
			p = at + 1
			if line == "" || strings.HasSuffix(line, ".") || strings.HasSuffix(line, "。") || strings.HasSuffix(line, "!") || strings.HasSuffix(line, "?") {
				cut = at
				next = p
				break
			}
		}
		segment := s[:cut]
		s = s[next:]
		if len(segment) < 8 {
			continue
		}
		clean := fold(segment)
		if len([]rune(clean)) < 5 {
			continue
		}
		r.sections++
		if has(clean, sectionWords) {
			r.openSections++
		}
		if r.sections > 1 && r.openSections < r.sections {
			r.unbound = true
			return
		}
	}
}

var sectionWords = strings.Fields("게재 게시 배포 공지 공고문 발표한 발간 공개한 공개된 개방한 공개중 공개했습니다 누리집 관보 홈페이지 공개사이트 일반에공개 공표 열람가능")

func scope45(d *Decision, f *Facts, b *batchState, c *Coverage, complete, hazard bool) {
	r := f.scope

	raised := r.statute || r.security || r.protected
	caution := r.caution || f.flags.rel.caution || f.flags.objection
	contract := r.commercial || r.person
	public := r.public || f.public || f.flags.publication || f.impact.publicPair
	// A signed file identity does not establish publication of each unrelated section.
	veto := raised || contract || r.regulated || c.Units > 1 || r.uncoveredSections()
	if r.caution {
		d.safeProof = false
		d.trialOK = false
	}
	if veto {
		d.safeProof = false
		d.trialOK = false
		d.OpenEvidence = ""
		if d.Candidate == "O" {
			d.nominate("REVIEW")
			d.settle("REVIEW")
			if complete && !hazard {
				d.HoldReason = "context_unknown"
			}
		}
	}
	if raised {
		d.highConcern = true
		d.deferPossible = false
		if d.Disposition == "S" {
			d.settle("REVIEW")
			d.HoldReason = "possible_C"
		}
	}
	if !complete || hazard || aiMode != "full" || caution {
		return
	}
	if raised || contract {
		d.ScopeLine = r.at
		if raised {
			d.Explanation = append(d.Explanation, "법령상 제한·안전 관련 보호 단서 확인 · 적용 범위 점검")
		} else {
			d.Explanation = append(d.Explanation, "거래 당사자와 개별 금액·거래 조건이 같은 구간에 있음")
		}
	}
	if public && (raised || contract || r.regulated) && d.Disposition == "REVIEW" {
		d.deferPossible = false
		d.HoldReason = "mixed_scope"
		d.contextType = "mixed_scope"
		d.Explanation = append(d.Explanation, "공개 표시와 별도 보호 근거가 공존 · 전체 공개로 확대 금지")
		return
	}
	if r.regulated && r.catalog && d.Disposition == "S" {
		d.settle("REVIEW")
		d.HoldReason = "possible_C"
		d.highConcern = true
		d.deferPossible = false
		d.Explanation = append(d.Explanation, "규제 대상 업무의 목록 또는 요약 · 기관 세부 근거가 빠져 보호 수준 재확인")
		return
	}
	if d.Disposition != "REVIEW" || public || f.flags.attached || f.impact.reference || b.unknown {
		return
	}
	if d.Candidate == "S" && !d.highConcern && !r.catalog && !r.regulated && !b.anyC && !f.impact.critical && (f.seen["PII"] || f.seen["PASSPORT"]) && (f.flags.sProof || b.hit) {
		d.settle("S")
		d.HoldReason = ""
		d.Explanation = append(d.Explanation, "식별번호 형식과 개인정보의 추가 근거가 일치 · 반출 승인 별도")
		return
	}
	if raised && (r.protected || r.security && (b.anyC || f.C || f.flags.cCue) || r.statute && b.anyC) {
		d.nominate("C")
		d.settle("C")
		d.HoldReason = ""
		d.Explanation = append(d.Explanation, "동일 구간의 구체적 보호 근거가 연결됨 · 반출 승인 별도")
		return
	}
	if contract && !d.highConcern && d.Candidate != "C" && !f.impact.critical {
		if d.Candidate == "REVIEW" {
			d.nominate("S")
			d.HoldReason = "S_signal"
		}
		if (r.restricted || r.person) && (b.anyS || f.S || f.flags.sProof || b.hit) && !r.catalog {
			d.settle("S")
			d.HoldReason = ""
		}
	}
}
