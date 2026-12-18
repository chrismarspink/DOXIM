package main

import (
	"fmt"
	"io"
	"strings"
)

var brief bool

func printSummary(w io.Writer, d Decision) error {
	var b strings.Builder
	r := d.Report
	grade := r.Grade
	if grade == "UNDETERMINED" {
		grade = "판정 근거 부족"
	}
	modeName := "보관용"
	if r.Use == "export" {
		modeName = "전송용"
	}
	fmt.Fprintf(&b, "%s · %s · %s\n추천 등급  %s    검사 결과  %s\n", productName, version, modeName, grade, d.Disposition)
	p := r.Enforcement
	name := map[string]string{"ALLOW": "허용", "DENY": "거부", "REVIEW": "보류"}[p.Decision]
	fmt.Fprintf(&b, "%s 정책  %s (%s) · %s\n다음 조치  %s\n", modeName, name, p.Code, p.Detail, p.Next)
	if d.Coverage.OCRStatus != "" {
		fmt.Fprintf(&b, "이미지 판독  %s · 완료 %d / 시도 %d · 저신뢰 구역 %d\n", ocrMessage(d.Coverage.OCRStatus), d.Coverage.RecognizedImages, d.Coverage.OCR, d.Coverage.Uncertain)
	}
	if p.Inspection != "SCANNED" {
		b.WriteString("검사 상태  미검사 또는 판독 미완료\n")
	}
	if p.Human {
		b.WriteString("담당자 검토  지금 필요\n")
	} else if p.Appeal {
		b.WriteString("담당자 검토  이의신청 또는 재요청 시\n")
	} else {
		b.WriteString("담당자 검토  현재 요청 없음\n")
	}
	if r.Use == "archive" {
		action := map[string]string{"retain_grade": "현재 판정 유지", "review": "확인 필요", "isolate": "격리 요청", "protect_until_request": "보호 상태로 보관 후 재확인"}[r.Action]
		fmt.Fprintf(&b, "보관 권고  %s    최소 보호  %s\n", action, r.Floor)
	}
	b.WriteString("반출 승인  없음 · 전송 전 ECM 확인 필수\n")
	fmt.Fprintf(&b, "본문 검사  %d / %d 바이트 · 추출된 텍스트 기준\n", d.Coverage.Scanned, d.Coverage.Text)
	b.WriteString("\n판정 근거\n")
	for _, e := range d.Explanation {
		fmt.Fprintf(&b, "- %s\n", strings.Join(strings.Fields(e), " "))
	}
	for _, x := range r.Basis {
		if x.Code == "context_model" || x.Code == "koelectra" || len(d.Explanation) == 0 {
			fmt.Fprintf(&b, "- %s\n", x.Detail)
		}
	}
	b.WriteString("\n확인하지 못한 사항\n")
	if len(r.Gaps) == 0 {
		b.WriteString("- 추가로 기록된 불확실성 없음 · 안전 보증은 아님\n")
	}
	for _, x := range r.Gaps {
		fmt.Fprintf(&b, "- %s\n", x.Detail)
	}
	b.WriteString("\n전송 전 확인\n")
	for i, x := range r.Check {
		fmt.Fprintf(&b, "%d. %s\n", i+1, x.Detail)
	}
	b.WriteString("\n신뢰도 수치  독립 검증 전이므로 표시하지 않습니다.\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func ocrMessage(state string) string {
	switch state {
	case "recognized":
		return "검출 구역 처리 완료"
	case "low_confidence":
		return "낮은 인식 신뢰도"
	case "processing_error":
		return "이미지 처리 실패"
	case "truncated":
		return "영역 수 한도 초과"
	case "no_text":
		return "글자 미검출 또는 판독문 없음"
	default:
		return "원본 확인 필요"
	}
}
