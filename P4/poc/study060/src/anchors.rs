//! General purpose groups, independent of model input, agency ids and test answers.
use anyhow::Result;
use doxim_p4_044::Level;
use regex::{Regex, RegexSet};
pub struct Filter {
    roles: RegexSet,
    split: Regex,
    code: Regex,
}
#[derive(Debug, Clone)]
pub struct Mark {
    pub key: &'static str,
    pub grade: Level,
    pub lo: usize,
    pub hi: usize,
}
impl Filter {
    pub fn new() -> Result<Self> {
        let roles = RegexSet::new([
            r"(?i)(?:대외비|기밀|비밀|confidential|secret)", //0
            r"지정|분류|책정|보호기간|지정기간|보안등급",
            r"유효|유지|해제되지|해제\s*전|효력.{0,10}(?:있|계속)|지정\s*중",
            r"지정.{0,8}(?:해제[됐되하했]|취소|만료)|효력.{0,5}(?:상실|종료|소멸|없)|유효.{0,5}(?:않|아니|없)|유지.{0,5}않|비밀.{0,4}(?:아니|해제됨)|해제\s*완료",
            r"개인별|직원별|사원별|직원\s*[가-힣]{2,4}(?:\s|의|은|이|$)|[가-힣]{2,4}\s*(?:주무관|대리|부장|과장|사원|팀장|차장|상무|선임|교사|씨|님)(?:\s|의|은|께|$)|(?:성명|이름)\s*[:：]\s*[가-힣]{2,4}|(?:사번|학번|수험번호|접수번호|환자번호|고객번호)\s*[:：]?\s*[a-zA-Z0-9-]{3,}",
            r"급여|연봉|성과급|상여금|월급|월봉|급료|임금|봉급|수당|압류|공제액|퇴직금|실수령|원천징수",
            r"[0-9][0-9,.]*\s*(?:억|천만|백만|만|천)?\s*원|₩\s*[0-9,]+",
            r"진단명|질병명|치료기록|투약|건강검진|병력|가족력|처방|검사\s*결과|상병",
            r"(?:진단명|소견|상병|병력|진단|처방)\s*[:：]\s*[가-힣A-Za-z0-9]{2,}|[가-힣]{2,8}(?:증|암|염|병)\s*(?:진단|확진|투약)",
            r"평가|면접|성적|채점|고과|시험|심사",
            r"[0-9]+(?:\.[0-9]+)?\s*(?:점|등|위)(?:\s|[,.]|$|으로|을|이)|(?:점수|순위|등급)\s*[:：]\s*[A-F0-9]",
            r"징계|인사위원회|처분|의결|인사기록",
            r"파면|정직\s*(?:[0-9]|한|두|세)|견책|강등|해임|감봉\s*(?:[0-9]|한|두|세)|직위해제",
            r"(?i)(?:계좌번호|입금계좌|환급계좌|대출계좌|카드번호|계좌\s*[:：])",
            r"\b[0-9]{2,6}[- ][0-9]{2,6}[- ][0-9-]{3,12}\b|\b[0-9]{10,16}\b",
            r"서식|빈칸|예시|문법|교육용|모의\s*자료|작성\s*요령|예문|용어\s*설명|기재\s*방법|연습문제|일러두기|사례집",
            r"총계|평균|통계|집계|비식별|익명화|가명처리|마스킹|항목만|제외하|기재되지|포함하지|개인별.{0,12}(?:없|아니)|개별.{0,10}(?:제외|삭제|없)",
            r"입찰|낙찰|제안서|심사위원|선정위원|응찰",
            r"개찰\s*전|낙찰.{0,6}(?:전|미확정)|심사\s*중|발표\s*전|미공표|공고\s*전|선정\s*전",
            r"예정가격|투찰금액|예정가|채점표|개별\s*점수|평가\s*점수|평점|평가위원별",
            r"계약|약정|협약|비밀유지|공급사|협력사|거래처",
            r"원가|마진율|배분율|공급단가|할인율|수수료율|이익률|수익배분",
            r"비공개|외부\s*제공\s*금지|영업비밀|공개\s*금지|누설\s*금지|비밀유지",
            r"\d+(?:\.\d+)?\s*[%％]|[0-9]+\s*:\s*[0-9]+",
        ])?;
        Ok(Self {
            roles,
            split: Regex::new(r"[。!?]+|\.(?:\s+|$)|\n\s*\n")?,
            code: Regex::new(
                r"(?i)(?:비밀번호|접속암호|인증키|api[_ -]?key|접속\s*토큰|access[_ -]?token)\s*[:=：]\s*[a-z0-9+_./!=#@-]{10,}",
            )?,
        })
    }
    pub fn scan(&self, t: &str) -> Vec<Mark> {
        let mut v = vec![];
        let mut lo = 0;
        let mut prior_example = false;
        for hi in self.split.find_iter(t).map(|m| m.end()).chain([t.len()]) {
            let s = &t[lo..hi];
            let a = lo;
            lo = hi;
            if s.trim().is_empty() {
                continue;
            }
            let m = self.roles.matches(s);
            let h = |i| m.matched(i);
            let example =
                h(15) || (prior_example && s.trim_start().starts_with(['“', '‘', '"', '「']));
            prior_example = h(15);
            if example {
                continue;
            }
            let mut emit = |key, grade| {
                v.push(Mark {
                    key,
                    grade,
                    lo: a,
                    hi,
                })
            };
            if h(0) && h(1) && h(2) && !h(3) {
                emit("ACTIVE_DESIGNATION", Level::C)
            }
            if self.code.is_match(s) {
                emit("SECRET_VALUE", Level::S)
            }
            if h(16) {
                continue;
            }
            if h(4) {
                if h(5) && h(6) {
                    emit("PAY_PERSON_AMOUNT", Level::S)
                }
                if h(7) && h(8) {
                    emit("MEDICAL_PERSON_VALUE", Level::S)
                }
                if h(9) && h(10) {
                    emit("EVALUATION_PERSON_VALUE", Level::S)
                }
                if h(11) && h(12) {
                    emit("DISCIPLINE_PERSON_DECISION", Level::S)
                }
                if h(13) && h(14) {
                    emit("FINANCIAL_ACCOUNT_PERSON", Level::S)
                }
            }
            if h(17) && h(18) && h(19) && (h(10) || h(6)) {
                emit("TENDER_BEFORE_RESULT", Level::S)
            }
            if h(20) && h(21) && h(22) && (h(6) || h(23)) {
                emit("COMMERCIAL_TERMS", Level::S)
            }
        }
        v
    }
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn role_checks() {
        let f = Filter::new().unwrap();
        for t in [
            "기밀 지정이\n현재 유효합니다.",
            "사번 4235의 상여금 310만원",
            "접수번호 7788, 면접 점수 54점",
            "성명: 가나래, 징계 의결은 감봉 2개월",
            "심사 중 입찰 예정가격 34억원",
            "비공개 공급사 계약 원가 13만 원",
            "고객번호 3777 입금계좌 000-000-0000",
            "환자번호 5580 진단명: 가상증",
        ] {
            assert!(!f.scan(t).is_empty(), "{t}")
        }
        for t in [
            "기밀 지정이 유효하지 않음.",
            "개인별 월급 평균은 250만 원",
            "교육용 예시입니다. “비밀 지정은 현재 유효함”",
            "지급 안내 200만 원",
            "사번 8877 기록. 전체 직원의 상여금 90만원",
            "사번 1234, 공제액 (   )원 기재 서식",
        ] {
            assert!(f.scan(t).is_empty(), "{t}")
        }
    }
}
