package guard

import "regexp"

// Recognize one concrete protected subject. Link a following sentence only
// if it refers back to the same identity or the disclosure of that record.
// A generic warning, another subject or a topic beyond a hard delimiter
// cannot turn contact information into proof of a danger to life.
const IdentityHarm = "ATTESTED_IDENTITY_HARM"

var (
	identityKey     = "(신원|신상정보|실명|성명|현재거처|현주소|숙소주소|이름|연락처|주소|재직기관|근무지|근무부서)"
	protectedRecord = regexp.MustCompile("^(해당|공익|내부|범죄|부패|가정폭력|비리|사건|수사|학대|보호대상|보호중인){0,2}" + alternativesFor("safetyWho") + "(의|별|의실제)?" + identityKey + "((과|와|및|·)(소속|근무지|소속부서|전화번호|근무부서|소속기관|연락처|성명|주소|이름|신분|실명|거처)){0,2}(은|는|이|가|을|를)(감사|조사|신변보호|보호|수사|지원)?(담당자|담당|담당직원|담당공무원|담당부서|조사관|수사관)?(만|만이|이|가|에게만)?(알도록|볼수있도록|열람하도록|따로|별도로|명부에|대장에|문서에|명단에|보고서에|기록에|그대로|직접){0,2}(기재|기록|수록|저장|보관|관리|명시|첨부|공유|전달|표시)(했다|하였다|됐다|되어있다|되어있습니다|한다|했습니다|합니다|중이다)$")
	backReference   = "((해당|위|이|그)?(기록|신분|정보|인적사항|신원|내용|주소|자료)(이|가|을|를))?"
	exposureActor   = "((가해자|피의자|상대방|조사대상자|피고인|가해자측|상대측)(이|가|에게|에게서|측에|측이)?)?"
	dangerClause    = regexp.MustCompile("^" + backReference + exposureActor + "(노출시|유출시|공개시|밝혀지면|드러나면|알려지면|유출되면|유출될경우|노출되면|노출될경우|공개되면|공개될경우|알게되면|확인하면|알게될경우|넘어가면)(당사자의|당사자가|직접적인|즉각적인|당사자에게|본인에게|심각한)?(신변위협|보복범죄|보복피해|보복|폭행|신변상위해|신변에위해|생명에위험|살해위협|신체적위해|위해|보복위협)(이|가|을|를|의)?(우려가크다|우려가있다|위험이있다|위험이크다|발생할수있다|생길수있다|당할수있다|예상된다|우려된다|우려됩니다|우려되어|우려되므로|받을수있다|발생할우려가있다|가능성이있다)(?:(?:조사|수사|심사|재판|보호)?(?:종료전까지|기간중|종결전까지|종결까지)?(?:엄격히|별도로|철저히)?(?:관리|통제|보호|제한|차단|비공개로관리|열람을제한)(?:한다|합니다|중이다))?$")
)

func disclosedIdentity(first, second string) bool {
	return len(first) >= 18 && len(first) <= 360 && len(second) >= 15 && len(second) <= 360 && protectedRecord.MatchString(first) && dangerClause.MatchString(second)
}
