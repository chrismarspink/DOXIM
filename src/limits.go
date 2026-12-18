package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const productName = "DOXIM Phase2"
const version = "p2.68"
const mib = 1 << 20

type limits struct {
	File    int      `json:"file_mib"`
	Text    int      `json:"text_mib"`
	Pages   int      `json:"pdf_pages"`
	Images  int      `json:"ocr_images"`
	MinSide int      `json:"min_short_px"`
	Formats []string `json:"formats"`
}
type profiles struct {
	Archive limits `json:"archive"`
	Export  limits `json:"export"`
}

var active = limits{20, 5, 100, 32, 320, strings.Fields("text docx pptx hwpx xlsx pdf image")}
var scopeID string

func (l limits) allows(s string) bool {
	if s == "jsonl" {
		s = "text"
	}
	for _, x := range l.Formats {
		if x == s {
			return true
		}
	}
	return false
}
func (l limits) valid() bool {
	if l.File < 1 || l.File > 20 || l.Text < 1 || l.Text > 20 || l.Pages < 1 || l.Pages > 50000 || l.Images < 0 || l.Images > 500 || l.MinSide < 1 || l.MinSide > 40000 || len(l.Formats) == 0 {
		return false
	}
	seen := map[string]bool{}
	for _, s := range l.Formats {
		switch s {
		case "text", "docx", "pptx", "hwpx", "xlsx", "pdf", "image":
		default:
			return false
		}
		if seen[s] || s == "image" && l.Images == 0 {
			return false
		}
		seen[s] = true
	}
	return true
}

// Reject duplicate keys, spelling variants, null and missing fields before interpreting a policy.
func readScope(b []byte) (profiles, error) {
	var a profiles
	err := fmt.Errorf("판정 범위 설정 오류 · archive/export와 필수 항목, 숫자 범위 및 형식을 확인하세요")
	b = bytes.TrimPrefix(b, []byte{239, 187, 191})
	d := json.NewDecoder(bytes.NewReader(b))
	var object func(int) bool
	object = func(depth int) bool {
		t, e := d.Token()
		if e != nil || t != json.Delim('{') {
			return false
		}
		keys := map[string]bool{}
		for d.More() {
			k, e := d.Token()
			s, ok := k.(string)
			if e != nil || !ok || keys[s] {
				return false
			}
			keys[s] = true
			if depth == 0 {
				if (s != "archive" && s != "export") || !object(1) {
					return false
				}
			} else {
				switch s {
				case "file_mib", "text_mib", "pdf_pages", "ocr_images", "min_short_px", "formats":
				default:
					return false
				}
				var v json.RawMessage
				if d.Decode(&v) != nil || string(v) == "null" {
					return false
				}
			}
		}
		t, e = d.Token()
		return e == nil && t == json.Delim('}') && (depth == 0 && len(keys) == 2 || depth == 1 && len(keys) == 6)
	}
	if !object(0) || d.Decode(new(any)) != io.EOF || json.Unmarshal(b, &a) != nil || !a.Archive.valid() || !a.Export.valid() {
		return a, err
	}
	return a, nil
}
func configure(path string) error {
	if path == "" {
		path = filepath.Join(root, "scope.json")
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(b) > 65536 {
		return fmt.Errorf("판정 범위 설정 파일 읽기 실패 또는 64KiB 초과")
	}
	a, e := readScope(b)
	if e != nil {
		return e
	}
	active = a.Archive
	if usage == "export" {
		active = a.Export
	}
	scopeID = fmt.Sprintf("%x", sha256.Sum256(encode(a)))
	return nil
}

type LimitHit struct {
	Code   string `json:"code"`
	Actual int    `json:"observed"`
	Bound  int    `json:"limit"`
	Unit   string `json:"unit"`
}

func (c *Coverage) outside(code string, n, threshold int, unit string) {
	if c.Exclusion == nil {
		c.Exclusion = &LimitHit{code, n, threshold, unit}
	}
	c.SourceComplete = false
}
func (c *Coverage) admit(format string) bool {
	if c.Exclusion != nil {
		return false
	}
	if !active.allows(format) {
		c.outside("scope_format", 0, 0, format)
		return false
	}
	return true
}
func (c *Coverage) imageBudget() bool {
	if c.Exclusion != nil {
		return false
	}
	if c.OCR >= active.Images {
		c.outside("scope_raster", c.OCR+1, active.Images, "images")
		return false
	}
	return true
}
func (c *Coverage) raster(w, h int, standalone bool) bool {
	if !c.imageBudget() {
		return false
	}
	if w > 40000 || h > 40000 {
		c.outside("scope_pixels", max(w, h), 40000, "px")
		return false
	}
	if w*h > 40000000 {
		c.outside("scope_pixels", w*h, 40000000, "px")
		return false
	}
	if standalone && min(w, h) < active.MinSide {
		c.outside("scope_resolution", min(w, h), active.MinSide, "px")
		return false
	}
	return true
}
func excluded(c Coverage) Decision {
	r := c.Exclusion
	d := pending("정책상 판정 범위 밖 · 자동 등급 없음 · 반출 보류")
	d.HoldReason = r.Code
	d.Coverage = c
	d.Use = usage
	d.Route = "officer"
	return d
}
func oversized(n int, format string) Decision {
	c := Coverage{Format: format, Bytes: n}
	c.outside("scope_file", n, active.File*mib, "bytes")
	return excluded(c)
}
func (d *Decision) identify() {
	d.Product = productName
	d.Version = version
	d.ScopeID = scopeID
	d.Use = usage
	if d.Disposition == "REVIEW" {
		switch {
		case d.HoldReason == "agency_scope" || d.HoldReason == "scope_format" || d.HoldReason == "scope_raster":
			d.LimitType = "administrative"
		case d.Coverage.Exclusion != nil || !d.Coverage.SourceComplete || !d.Coverage.RulesComplete || !d.Coverage.ModelComplete:
			d.LimitType = "physical"
		case d.HoldReason == "public_source" || d.HoldReason == "press_contact" || d.HoldReason == "attachment_scope":
			d.LimitType = "administrative"
		default:
			d.LimitType = "logical"
		}
	}
	switch {
	case d.Coverage.Exclusion != nil:
		d.Stage = "outside_scope"
	case d.Disposition == "O" && d.Approval:
		d.Stage = "signed_public"
	case d.Disposition == "C" || d.Disposition == "S":
		d.Stage = "protected"
	case d.Coverage.rasterProblem():
		d.Stage = "ocr_recheck"
	case !d.Coverage.SourceComplete || !d.Coverage.RulesComplete || !d.Coverage.ModelComplete:
		d.Stage = "source_repair"
	case d.HoldReason == "public_source":
		d.Stage = "approval_check"
	default:
		d.Stage = "context_review"
	}
}
func unsupported(ext string) bool {
	switch ext {
	case "", ".txt", ".text", ".csv", ".tsv", ".md", ".json", ".log", ".xml", ".html", ".htm", ".pdf", ".docx", ".xlsx", ".pptx", ".hwpx", ".png", ".jpg", ".jpeg":
		return false
	}
	return true
}
func init() {
	questions["agency_scope"] = "소관 부서와 업무, 해당 비공개 기준의 적용 범위를 확인하세요. 상위 보호 가능성이 해소될 때까지 C 수준으로 보관하세요."
	for k, v := range map[string]string{
		"scope_file":       "원본 용량 한도 초과. 담당자가 대용량 처리 경로 또는 원본 재접수를 지정하세요.",
		"scope_text":       "추출한 본문이 한도를 넘었습니다. 본문 한도 변경이나 전체 문서 별도 검사를 결정하세요.",
		"scope_pages":      "PDF 쪽수 한도 초과. 별도 일괄 검사 또는 전용 정책을 지정하세요.",
		"scope_raster":     "이미지 판독이 제외되었거나 OCR 수량 한도를 넘었습니다. 이미지 허용 범위나 별도 검사 경로를 결정하세요.",
		"scope_resolution": "원본 이미지의 짧은 변이 기준보다 작습니다. 고해상도 원본을 요청하세요.",
		"scope_pixels":     "이미지 크기가 안전 한도를 넘었습니다. 원본을 보존하고 전용 검사 경로를 지정하세요.",
		"scope_format":     "현재 허용하지 않는 형식입니다. 지원 형식으로 원본 재접수 또는 별도 검사를 지정하세요.",
	} {
		questions[k] = v
	}
}
