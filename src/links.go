package main

import (
	"fmt"
	"golang.org/x/text/unicode/norm"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Only typed, explicit references may unify distant evidence. Never output raw identifiers.
type Link struct {
	Kind   string   `json:"subject"`
	Rule   string   `json:"relation"`
	Rank   string   `json:"minimum"`
	Places []string `json:"evidence"`
}
type record struct {
	kind    string
	fact    map[string]string
	stop    string
	distant bool
}
type ledger struct {
	index               map[string]*record
	records             []*record
	ambiguous, overflow bool
}

var idRx = regexp.MustCompile("(?i)(거래|계약|협상|사업|안건|투자|필지|사건|지원자|응시|수험|신청|접수|고객|민원|심사|대상자|환자|문서)[ \\t]*(?:번호|코드|[iI][dD])?[ \\t]*[:=#]?[ \\t]*([a-zA-Z]{1,10}[-_]?[0-9]{1,14}|[0-9]{4,16})")
var otherRx = regexp.MustCompile("(?i)\\b[a-z]{1,10}[-_]?[0-9]{1,14}\\b")
var factDefs = []struct {
	name string
	rx   *regexp.Regexp
}{
	{"협상 진행", regexp.MustCompile("협상(상태)?(은|이)?(현재)?(진행중|중|조율중)|교섭중|진행중인협상")},
	{"미공표", regexp.MustCompile("미공표|미공개|공표하지않|공개하지않|공표전|공개전|비공개")},
	{"하한 금액", regexp.MustCompile("(최저매도가격|최저수용액|최저매각가격|최저매도금액|최소수용금액|협상최저선|협상하한|최저가격|하한액)(은|는|이|가|금액)?[0-9]+(억|만|천|백)?원|(?:최저매도가격|협상최저선|최저수용액|최저매각가격|최저매도금액|최소수용금액)[0-9]{4,}")},
	{"투자 대상", regexp.MustCompile("국유재산|부동산|토지|필지|자금운용|투자계획|예탁금")},
	{"매입 계획", regexp.MustCompile("매입|매각|예정가격|예정가|개발계획|운용계획|성과분석|투자계획")},
	{"사전 이익", regexp.MustCompile("선매입|선점|투기|차익|매점매석|매집|재산상손실")},
	{"위험 대상", regexp.MustCompile("보호대상|증인|피해자|신고자|제보자")},
	{"현재 위치", regexp.MustCompile("거처|주소|피신처|은신|위치|거주지|동선|숙소")},
	{"신체 위험", regexp.MustCompile("보복|생명.{0,6}(위험|위태|위협)|신체.{0,5}(위해|위협)")},
	{"식별 대상", regexp.MustCompile("신청인|실명|성명|개인별|고객명|환자명|수령인")},
	{"민감 내역", regexp.MustCompile("진료내역|병력|진단명|연체액|계좌잔액|상환내역|급여명세|질병명")},
	{"개별 평가", regexp.MustCompile("(면접|평가의견|심사위원의견|채점결과).{0,25}(미흡|우수|탁월|부족|부적합|적합|점수|[0-9]+점)")},
}
var retract = regexp.MustCompile("취소|철회|가정하면|인용|예시문|계약종료|협상(이)?(종료|끝)|종결|무효|공개완료|공표완료|발표완료|이미공표|이미공개|공표했다|공개했다|공개되었|가명처리|피해가없|하지않음|사실무근|해당없음|위험이없|차익.{0,18}(없다|불가능|얻지못|할수없)|가려진|익명화|해제되")

func (l *ledger) accept(raw, where string) { l.capture(raw, where, false) }
func (l *ledger) capture(raw, where string, far bool) {
	if !idRx.MatchString(raw) {
		return
	}
	matches := idRx.FindAllStringSubmatchIndex(raw, 33)
	if len(matches) > 32 {
		l.ambiguous = true
		return
	}
	key, kind, num := "", "", ""
	for _, m := range matches {
		if m[5] < len(raw) && strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-", rune(raw[m[5]])) {
			l.ambiguous = true
			return
		}
		ty, id := raw[m[2]:m[3]], strings.ToUpper(raw[m[4]:m[5]])
		if key != "" && (ty != kind || id != num) {
			l.ambiguous = true
			return
		}
		kind, num, key = ty, id, ty+"/"+id
	}
	for _, id := range otherRx.FindAllString(raw, -1) {
		if strings.ToUpper(id) != num {
			l.ambiguous = true
			return
		}
	}
	if key == "" {
		return
	}
	r := l.index[key]
	if r == nil {
		if len(l.records) >= 65536 {
			l.overflow = true
			return
		}
		r = &record{kind: strings.Clone(kind), fact: map[string]string{}}
		l.index[key] = r
		l.records = append(l.records, r)
	}
	x := fold(raw)
	if retract.MatchString(x) {
		r.stop = where
	}
	if kind == "지원자" || kind == "응시" || kind == "수험" {
		if r.fact["지원자"] == "" {
			r.fact["지원자"] = where
		}
	}
	for _, a := range factDefs {
		if r.fact[a.name] == "" && a.rx.MatchString(x) {
			r.fact[a.name] = where
			if far {
				r.distant = true
			}
		}
	}
}
func (l *ledger) read(t, place string) {
	t = norm.NFKC.String(t)
	if !idRx.MatchString(t) {
		return
	}
	line := 1
	for raw := range strings.SplitSeq(t, "\n") {
		if idRx.MatchString(raw) {
			for _, p := range strings.FieldsFunc(raw, func(c rune) bool { return c == ';' || c == '。' || c == '!' || c == '?' }) {
				if !idRx.MatchString(p) {
					continue
				}
				loc := fmt.Sprintf("%s %d행", place, line)
				if len(p) < 500 || utf8.RuneCountInString(p) <= 500 {
					l.accept(p, loc)
					continue
				}
				// For a long line, inspect the entire clause containing each explicit
				// identifier. A fact only seen outside the short window counts
				// as an unresolved link, not proof of attribution.
				for phrase := range strings.SplitSeq(p, ".") {
					ix := idRx.FindStringIndex(phrase)
					if ix == nil {
						continue
					}
					if utf8.RuneCountInString(phrase) <= 500 {
						l.accept(phrase, loc)
						continue
					}
					if idRx.MatchString(phrase[ix[1]:]) {
						l.capture(phrase, loc, true)
						continue
					}
					// Validate the whole identifier and scope before recording
					// any local evidence to avoid a clipped identifier prefix.
					if ix[1] < len(phrase) && strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-", rune(phrase[ix[1]])) {
						l.ambiguous = true
						continue
					}
					pre := max(0, ix[0]-115)
					for pre > 0 && !utf8.RuneStart(phrase[pre]) {
						pre--
					}
					end := min(len(phrase), ix[1]+650)
					for end < len(phrase) && !utf8.RuneStart(phrase[end]) {
						end++
					}
					l.accept(phrase[pre:end], loc)
					l.capture(phrase, loc, true)
				}
			}
		}
		line++
	}
}

type template struct {
	label, level string
	parts        []string
}

var joins = []template{
	{"보호 대상의 위치와 신체 위험", "C", []string{"위험 대상", "현재 위치", "신체 위험"}},
	{"미공표 협상과 하한액", "S", []string{"협상 진행", "미공표", "하한 금액"}},
	{"미공개 계획과 사전 거래 이익", "S", []string{"미공표", "투자 대상", "매입 계획", "사전 이익"}},
	{"개인과 민감 내역", "S", []string{"식별 대상", "민감 내역"}},
	{"지원자와 개별 평가", "S", []string{"지원자", "개별 평가"}},
}

func (l *ledger) finish(f *Facts, c *Coverage) []Link {
	var out []Link
	if l.overflow || l.ambiguous {
		f.block = true
		c.warn("복수 식별자·긴 행·추적 한도 등 귀속 불명확 · 원거리 확정 보류")
	}
	for _, r := range l.records {
		any := false
		for _, j := range joins {
			where := []string{}
			for _, k := range j.parts {
				if r.fact[k] == "" {
					break
				}
				where = append(where, k+" @ "+r.fact[k])
			}
			if len(where) != len(j.parts) {
				continue
			}
			any = true
			level := j.level
			if r.stop != "" || l.overflow || l.ambiguous || r.distant {
				if r.distant {
					c.warn("긴 문장 내 원거리 근거 · 대상 귀속 재확인")
					f.block = true
				}
				level = "REVIEW"
				f.conflict = true
				if r.stop != "" {
					where = append(where, "취소·예외 @ "+r.stop)
				}
			}
			c.LinkCount++
			if len(out) < 24 {
				out = append(out, Link{r.kind, j.label, level, where})
			}
			f.add("join:"+j.label+level, level, "동일 "+r.kind+" 식별자 · "+j.label+" · "+level)
		}
		if !any && (r.fact["하한 금액"] != "" || r.fact["미공표"] != "" || r.fact["위험 대상"] != "" || r.fact["민감 내역"] != "") {
			f.uncertain = true
		}
	}
	if c.LinkCount > len(out) {
		c.warn("연결 표시는 24개까지 · 전체 연결 수는 links_found")
	}
	return out
}
