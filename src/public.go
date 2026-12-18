package main

import "fmt"

// Publish and classify are separate actions. Publicity cues are only affirmative
// if an actual public object can be linked to them inside the same span.
func init() {
	extraConcepts["%channel"] = "공식홈페이지 공지게시판 시정소식지 공공누리 안내판 뉴스룸 공식블로그 소식지 공보 관보 보도자료 누리집 보도매체 공식발표"
	extraConcepts["%act"] = "실었다 게재한 게재했다 배포했다 발표했다 발표하였다 공지된 공지한 알렸다 공시된 게시한 발간된 보도했다 공개한다 공개중 공표한 공표했다 공고한 내려받을수 열람가능 정식공개 발표자료 공개안내 공개통계 공개자료 공개데이터"
	extraConcepts["%guide"] = "관람시간 운영시간 개관시간 이용시간 개장시간 편의시설 휴관일 대중교통 이용안내 신청방법 참여방법 이용방법 이용수칙 신청절차 신청요령 모집요강 수강신청 안내서 시간표 행사일정 안내문 안내책자 관람료 이용요금 입장료 입장권 신청기간 교통안내 접수방법 공지사항 모집공고 운행시간 방문안내 운영일정 공연일정 시설이용 개방시간 접수기간 이용절차 행사안내"
	extraConcepts["%publicbody"] = "시청 도서관 박물관 미술관 공연장 문화센터 주민센터 구청 체육시설 안내센터 공공기관 교육청 시립 국립 대중교통 시민 주민 관람객 국민 누구나 방문객 일반인"
	extraConcepts["%report"] = "기자 뉴스 신문 보도자료 언론보도 통신사 일보 취재 연합뉴스"
	extraConcepts["%quote"] = "밝혔다 전했다 보도했다 발표했다 말했다 따르면 설명했다 덧붙였다"
	extraConcepts["%deny"] = "공개전 발표전 공표전 공지전 출고전 금지 내부용 내부전용 내부자료 내부한정 미확인 미승인 미공개 미발표 미정 미정인 무단 결재중 승인전 승인대기 유출주의 대외비 민감정보 기밀 일급비밀 극비 배포전 배포금지 진행중 확정전 협상중 초안 보류 철회 취소 삭제요청 보도유예 엠바고 가안 임시본 공개예정 게시예정 게시할 배포예정 공개할예정 공개되지않 공개한적없 게재하지않 보안해제전 발행예정 미게시 제한공개 공개금지 confidential embargo secret password privatekey apikey accesstoken"
	extraConcepts["%specific"] = "여권 계좌 주민등록 휴대전화 휴대폰 생년월일 신분증 전화번호 연락처 주소지 수험번호 거래명세 명단 고객번호 서명날인 비밀번호 성적표 인사평가 평가표 채점표 개별점수 환자명 수신자별 진료기록 개인정보 실명 명부"
	extraConcepts["%public_role"] = "학생 이용자 신청자 참가자 응시자 소비자 참여자 직원 고객 근로자 장애인 입주자 사업주 납세자"
}

type publicationEvidence struct {
	veto, personal, audience bool
	kind                     string
	line                     int
}

func (e *publicationEvidence) observe(m Matches, line int) {
	e.veto = e.veto || m.has("%deny", "#stop", "future", "$disagree", "$tainted")
	e.personal = e.personal || m.has("%specific", "privateData", "$priv", "$secretBusiness", "$stage", "secretValue", "$name", "$named", "$inside", "$privateValue")
	if e.veto || e.personal {
		return
	}
	// Avoid joining an audience term with a name, record or score on another line.
	pair := func(a, b string) bool {
		return len(m[a]) > 0 && len(m[b]) > 0 && len(bind(m, []string{a, b}, nil)) == 2
	}
	for _, hit := range m["identity"] {
		if len(bind(Matches{"actor": []SpanHit{hit}, "guide": m["%guide"]}, []string{"actor", "guide"}, nil)) != 2 || !m.has("%public_role") {
			e.personal = true
			return
		}
		matches := false
		for _, role := range m["%public_role"] {
			if role.a == hit.a && role.b == hit.b {
				matches = true
				break
			}
		}
		if !matches {
			e.personal = true
			return
		}
		e.audience = true
	}
	if e.kind != "" {
		return
	}
	for _, act := range []string{"#done", "$published", "$completed", "%act", "%channel", "#channel", "published"} {
		if !m.has(act) {
			continue
		}
		for _, obj := range []string{"%guide", "$artifact", "#info", "$safeForm", "benign"} {
			if pair(act, obj) {
				e.kind = "publication"
				e.line = line
				return
			}
		}
	}
	if pair("%publicbody", "%guide") {
		e.kind = "guide"
		e.line = line
		return
	}
	if pair("%report", "%quote") {
		e.kind = "news"
		e.line = line
	}
}
func (d *Decision) recoverPublic(f *Facts, b *batchState, c *Coverage) {
	e, q, z, r := f.publication, f.flags, f.impact, f.scope
	// Never convert a protected recommendation or an unresolved nonpublic section to O.
	if e.veto {
		d.safeProof = false
		if d.Candidate == "O" {
			d.nominate("REVIEW")
			d.HoldReason = "publication_conflict"
			d.OpenEvidence = ""
			d.Explanation = append(d.Explanation, "공개 시점·제한 단서 확인 · 공개 추천 보류")
		}
		return
	}
	if d.Disposition != "REVIEW" || d.Candidate != "REVIEW" && d.Candidate != "O" || aiMode != "full" || mode == "off" || c.Format != "text" && c.Format != "jsonl" || c.Units != 1 || c.OCR > 0 || c.Windows != 1 || c.Text <= 0 || c.Scanned != c.Text || !c.SourceComplete || !c.ModelComplete || !c.RulesComplete || c.Exclusion != nil || c.Uncertain > 0 || c.FailedImages > 0 || c.BlankImages > 0 {
		return
	}
	if d.contextType != "" || d.highConcern || f.localC || f.localS || f.C || f.S || f.block || f.risk || f.uncertain || f.conflict || f.criticalHint || f.pendingDetail || f.seen["STAMP"] || f.seen["MASK"] || q.attached || q.phone || q.cCue || q.cProof || q.sProof || q.dirty || q.revoked || q.objection || q.rel.caution || q.rel.critical() || q.rel.deal || q.rel.market || q.rel.person || q.rel.context || q.rel.valueCue || e.personal || q.sCue && !e.audience {
		return
	}
	if z.sensitive || z.disallow || z.reference || z.critical || len(z.Items) > 0 || r.uncoveredSections() || r.caution || r.commercial || r.statute || r.security || r.protected || r.regulated || r.catalog || r.person || r.restricted {
		return
	}
	if b.unknown || b.miss || b.weak || b.hit || b.anyC || b.anyS || !b.anyO || !b.allDualO || b.strongest != "O" {
		return
	}
	if mode == "all" && !c.NERComplete {
		return
	}
	// Fallback only for a lexical evidence gap. Every sentence must be
	// consumed, and no protective finding or disagreement can be cleared.
	if len(r.notices) > 0 && e.kind == "" && d.Candidate == "REVIEW" && d.HoldReason == "evidence" &&
		b.kel.Grade == "O" && c.NERComplete && !q.sCue && !q.revoked && !q.objection {
		d.nominate("O")
		d.HoldReason = "public_source"
		d.OpenEvidence = "bound_publication"
		d.publicBasis = fmt.Sprintf("전체 %d문장에 대상·경로·공개 완료 표현이 연결됨 · 실제 게시 및 승인 여부 별도 확인", len(r.notices))
		d.Explanation = append(d.Explanation, d.publicBasis)
		return
	}
	// For an otherwise clear but unmarked copy, require two independent records
	// for the exact bytes, fresh for this policy and purpose. No permission to send.
	if e.kind == "" {
		if !c.matchedCopy || b.kel.Grade != "O" || b.bestO < .90 || q.sCue {
			return
		}
		if d.Candidate == "REVIEW" {
			d.nominate("O")
			d.HoldReason = "public_source"
			d.OpenEvidence = "verified_copy"
			d.Explanation = append(d.Explanation, "두 서명 목록과 동일 판본 대조 · 본문에서 보호 근거 미검출")
		}
		d.safeProof = c.NERComplete
		return
	}
	// Public service notices need both a genre and an object. A news or guide
	// format alone never establishes release. Two model signals share one forward pass.
	if b.kel.Grade != "O" && (e.kind != "publication" || b.bestO < .90) {
		return
	}
	if d.Candidate == "REVIEW" {
		if d.HoldReason != "evidence" && d.HoldReason != "publication_conflict" && d.HoldReason != "public_source" {
			return
		}
		d.nominate("O")
		d.HoldReason = "public_source"
	}
	d.OpenEvidence = e.kind
	d.publicBasis = fmt.Sprintf("%d행 부근 · %s · 승인 및 반출 권한은 별도 확인", e.line, map[string]string{"publication": "공개·유통 표현과 안내 또는 집계 대상 연결", "guide": "일반 독자·시설과 이용 안내 연결", "news": "언론 출처와 인용·보도 표현 연결"}[e.kind])
	d.Explanation = append(d.Explanation, d.publicBasis)
	// Only signed exact copies with a complete PII scan can pass the later O gate.
	if c.NERComplete && b.kel.Grade == "O" && b.bestO >= .90 && !q.sCue {
		d.safeProof = true
	}
}
