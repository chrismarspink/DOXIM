package guard

import (
	regexp "doxim.local/ecm/internal/fastmatch"
	"strings"
)

var (
	Field28           = regexp.MustCompile("인적사항|진단명|진료|의료기록|병력|투약|자택|거주지|주소지|상세주소|집주소|계좌|급여|연봉|보수액|보상액|금융거래|거래내역|잔액|상환|신용등급|병명|징계|채무|진료내역|인사고과|면접점수|평가점수|채점결과|개별점수|성적표|개인연락처|휴대전화|휴대폰|전화번호|생년월일|이메일|연락망|연락처|주민등록번호")
	Removed28         = regexp.MustCompile("지웠|지운|뺀|뺐|공백으로|생략(했|한)|비어있|미기입|기입전|적지않|넣지않|싣지않|뺀뒤|지우고|제외(한|됐|하|했|된)|제거(한|하|했|된)|빼고|삭제(한|하|했|된|하였)|지우고|싣지않|실리지않|기재하지않|입력하지않|포함하지않|들어있지않|포함되지않|수록하지않|남지않|없[으며는다음고]|없이|비워(두|놓|뒀|둔)|공란|빈칸|빈서식|빈양식|미기재")
	BadSuffix28       = regexp.MustCompile("제외하지|삭제하지|제거하지|않은채|미삭제|비워두지|가리지않|제외못|누락된|덧붙|그대로(남|실|포함|보|있)|공개된것(이|은)아|공개한것(이|은)아|취소했|철회했|취소됨|발표를취소|공개를철회|앞으로공개|공개되지않|승인취소|승인철회|승인만료|전송금지|공개취소|대외배포불가|민감정보포함|개인정보포함|별도첨부|미가림|다시추가|다시넣|해제되지|해제취소|계정비번|접속토큰|개인키|개인비밀번호|보안키|인증번호|암호문|비밀키|accesskey|authtoken|privatekey|bearer|패스워드")
	Relink28          = regexp.MustCompile("재식별|대응표|대조표|매핑표|대응키|연결키|다시식별|복원가능|연계표|결합키|식별키|가명과실명")
	RelinkValue28     = regexp.MustCompile("전화번호|실명|주소|신원|성명|원래이름|상세주소|민원인|주민번호|개인식별|계좌|원래값|개인번호|인적사항|개인정보")
	ProtectedPerson28 = regexp.MustCompile("증인|참고인|피해자|보호중인신고(인|자)|제보자|목격자|신변보호|경호대상|보호대상|보호중인|가정폭력|범죄피해")
	Whereabouts28     = regexp.MustCompile("보호소|숙소|거처|소재지|거주|은신|위치|집주소|주소|병실|연락망|대피소|통학로|근무지|거소|이동경로|동선|출입시각|거주지|신상")
	ProtectedOrder28  = regexp.MustCompile("비밀유지명령|공개금지명령|누설금지명령|법률상비밀|법령상비밀|법률에따라비밀|법으로공개를금지|비밀로정한|법원명령|열람금지명령")
	OrderValid28      = regexp.MustCompile("유효|준수|적용|발령|효력|현재|계류|금지된|보호되는|제공할수없|외부제공불가|공개해서는안|진행중|사건기록")
	OrderExpired28    = regexp.MustCompile("해제|소멸|실효|효력없|효력상실|무효|해지|취소|철회|기각|만료|파기|종료|해소|기간경과|폐지|존재하지않")
	Military28        = regexp.MustCompile("군사|방위|국가안보|국방|군부대|군기지|작전|영토|방첩|외교|국제교섭|대외교섭|정부간|협상대표단|국가기반|국가중요|주요기반|치안시설|보안시설|중요시설|경호")
	NationalRisk28    = regexp.MustCompile("전력배치|병력배치|군사기밀|전시동원|방어선|경비배치|순찰경로|취약지점|출입통제|방호계획|경계공백|주파수|암호키|침투경로|국익|국가(의)?이익|국가에(중대한)?손[실해]|협상(전략|한계|최저|최종|마지노선)|비공개협상|교섭전략|대응전략|양보선|양보한도|작전계획|비공개전략|지하시설위치")
	Proceeding28      = regexp.MustCompile("압수|체포|재판|소송|수사|기소|구금|형사|경찰|잠복|검거|피의자|범죄|증거|증언|공판")
	Obstruct28        = regexp.MustCompile("인멸|도피|도주|검거에|수사에|잠복지|증거를없|조작할|수사방해|미집행|증거훼손|심리의공정|중대한지장|차질|기습|집행계획|방해할")
	Exam28            = regexp.MustCompile("시험|출제|채용|전형|심사|평가|면접|위원회|의결|채점|입찰|검사|공모|협의|감사|선발")
	Detail28          = regexp.MustCompile("응시자별|지원자별|개인별|심사위원별|위원별|평가위원|면접관|채점표|심사표|점수|평가의견|표결|정답|답안|문항|문제지|답안지|심사의견|우선순위|배점|순위|원점수|심사내용|감사계획|질문지")
	Unfair28          = regexp.MustCompile("사전에|사전노출|발표전|진행전|하기전|심사전|검토전|실시전|시행전|개최전|공정|심사중|미결|선정전|미공개|비공개|예정|다음|검토중|누설|유출|불공정|훼손|지장|방해|저해|명시|기록했|기재|실명|개인별|위원별")
	Trade28           = regexp.MustCompile("기업|업체|법인|사업자|회사|기술|특허|제품|상품|협력사|납품|거래처|제휴사|협력업체|계약상대|거래선|제조|영업비밀|생산공정")
	Secret28          = regexp.MustCompile("구매단가|원가|견적|수수료율|수수료산식|거래조건|공급가|단가표|공급단가|원재료비|제조법|배합|제조비|공정도|설계도|설계값|공정조건|조성비|거래처명단|마진율|제안가격|기술정보|노하우|생산비|가격산식|원천기술|비밀유지계약")
	CommercialRisk28  = regexp.MustCompile("독점|미공개|비공개|경쟁|손실|손해|영업상|이익|침해|재현|복제|모방|유출|불이익|비밀|핵심기술|고유|공개되지않")
	Interest28        = regexp.MustCompile("토지|부동산|개발|지번|보상|수용|분양|신도시|공급부지|입지|거래소|주식|증권|상장|주가|시세|매수|매도|지가|필지")
	Advantage28       = regexp.MustCompile("투기|선매|선점|사재기|시세차익|부당(한)?이익|재산상|특정인에게|사전매|불이익|거래차익|가격변동|사전거래|매매차익|부당(한)?손해|미공개중요정보")
	Residual28        = regexp.MustCompile("남아|남았|남긴|남겼|남겨둔|수록했다|직접적었다|함께적었|남겨|남는다|포함돼|포함하|그대로(있|실|보|적|기재|유지)|노출|확인가능|식별가능|드러나|읽힌|적혀|복원할수|기재되어|지우지않|미삭제|보인다|확인된다|실려있|가리지않")
	Negative28        = regexp.MustCompile("제외|삭제|지웠|지운|제거|제외한|제외된|비식별|익명|미포함|비어|포함하지|없다|없음|없이|안된다|할수없|공란|빈칸|기입하지|가렸다|빼고|뺀|예시|가상|모의|마스킹|가명|비워|생략|담지않|쓰지않|적지않")
	Lesson28          = regexp.MustCompile("교육용|예시|공개교재|안내문|사례집|가이드|허구|모의사례|일반지침|가정한|예시문|방법을설명|가상의|오해|문구만|피해예방|주의사항|안전수칙|표준서식|판례집|법령집|개념을설명|보도자료|밝혔다|전했다")
	Contrast28        = regexp.MustCompile("그러나|하지만|다만|반면|했으나|됐으나|었으나|였으나|웠으나|으나|지만|반대로|대신|후에도")
)

func Relationships(s string) (grade, reason string) {
	var lower string
	for _, sentence := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(".。!?;|", r) }) {
		// An adverse fact after a contrast is evaluated separately; e.g. removing
		// a name has no bearing on a bank account that is still visible.
		for _, t := range Contrast28.Split(sentence, -1) {
			if Lesson28.MatchString(t) || len(t) < 9 {
				continue
			}
			if ProtectedOrder28.MatchString(t) && OrderValid28.MatchString(t) && !OrderExpired28.MatchString(t) {
				return "C", "ACTIVE_DISCLOSURE_ORDER"
			}
			if Negative28.MatchString(t) && !Residual28.MatchString(t) {
				continue
			}
			if Negative28.MatchString(t) && Removed28.MatchString(t) && !BadSuffix28.MatchString(t) {
				continue
			}
			if ProtectedPerson28.MatchString(t) && Whereabouts28.MatchString(t) && !OrderExpired28.MatchString(t) {
				return "C", "PROTECTED_PERSON_LOCATION"
			}
			if Military28.MatchString(t) && NationalRisk28.MatchString(t) && !OrderExpired28.MatchString(t) {
				return "C", "STATE_OPERATIONAL_DETAIL"
			}
			if Proceeding28.MatchString(t) && Obstruct28.MatchString(t) && !OrderExpired28.MatchString(t) {
				return "C", "PROCEEDING_OBSTRUCTION"
			}
			switch {
			case Exam28.MatchString(t) && Detail28.MatchString(t) && Unfair28.MatchString(t):
				lower = "PENDING_ASSESSMENT_DETAIL"
			case Trade28.MatchString(t) && Secret28.MatchString(t) && CommercialRisk28.MatchString(t):
				lower = "PROPRIETARY_INFORMATION"
			case Interest28.MatchString(t) && Advantage28.MatchString(t):
				lower = "MARKET_ADVANTAGE"
			case Relink28.MatchString(t) && RelinkValue28.MatchString(t) && Residual28.MatchString(t):
				lower = "LINKABLE_REDACTION"
			case Field28.MatchString(t) && Residual28.MatchString(t) && !Negative28.MatchString(t):
				lower = "RESIDUAL_PERSONAL_FIELD"
			}
		}
	}
	if lower != "" {
		return "S", lower
	}
	return "", ""
}
