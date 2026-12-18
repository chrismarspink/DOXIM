package main

import "regexp"

// Validate the quantifier and scope of the claim, not the apparent
// friendliness of words surrounding it. No inference from a public section
// to a linked record. This pass can only withhold the new content signal.
var restrict58 = regexp.MustCompile("오직|일부|발췌|일절|한해서|한하여|한정|대상외|불포함|누락|생략|범위|대상에서|일부분|대신|나머지|그밖|이외|부분|단지|한해|요약|목차|발표분|한장|초록|먼저|별도|사본|전문|표지|부속|여기까지|이하|이상은|한쪽|원본|선별|구분하여|일단|비대상|이중|중에서|가운데|무관|관련없는|관계없|다른문서|다른내용|다른자료|별개|유일|달리|그외|각각|관련없")
var counter58 = regexp.MustCompile("미실시|논의중|미승인|미배포|불확실|불명|잘못|착오|불일치|엇갈|정해지지|결정되지|사실과|알수없|이견|다르|달라|변경|미수록|부정|아니|아님|불가|되지않|없습니다|않는|않습|않은|않았|아니라|못하|공개후|공표후|공지후|공시후|까지는|만료|제외|정정|추후|수정|전까지|비동의|유보|나중|조건부|조건에|따로|검토후|이후|보도전|대상아|어렵|실패|예외|반면|다만|단서|그러나")
var only58 = regexp.MustCompile("만($|[ \\t.,·]|은|을|이|도|큼|해|으로|의|가능|공개|열람|확인|인정|허용|볼수|게시|배포|공유|안내|제공|공표|게재|맞|대상)")
var unsafePredicate58 = regexp.MustCompile("위해(행위|위험|발생|시도|가능|예고|가할|가하|가한|예상|경고|가해|우려|입힐|대상|위협|요인|정도|내용|징후|지수|평가|여부|사례|신고|물질|가중|방지|사건|의도)")

func limited58(text string) bool {
	s := fold(text)
	return restrict58.MatchString(s) || counter58.MatchString(s) || only58.MatchString(text) || only58.MatchString(s) || unsafePredicate58.MatchString(s)
}
