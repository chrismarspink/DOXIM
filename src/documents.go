package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Unit struct{ text, place string }
type builder struct {
	doc    []Unit
	states []byte
	issues int
	c      *Coverage
}

func (b *builder) missing(reason string) { b.issues++; b.c.SourceComplete = false; b.c.warn(reason) }
func (b *builder) add(t, name string) {
	if b.c.Exclusion != nil {
		return
	}
	if len(t)+b.c.Text > active.Text*mib {
		b.c.outside("scope_text", len(t)+b.c.Text, active.Text*mib, "bytes")
		return
	}
	if !utf8.ValidString(t) || strings.ContainsAny(t, "\x00\uFFFD") {
		b.missing("문자 복원 오류 · 원본 확인 필요")
	}
	if len(t)+b.c.Text > maxExtract {
		b.missing("추출 본문 합계 80 MiB 초과")
		return
	}
	b.doc = append(b.doc, Unit{t, name})
	b.c.Text += len(t)
}
func parseDocument(raw []byte, ext string, c *Coverage) []Unit {
	b := builder{c: c}
	defer b.final()
	c.SourceComplete = true
	switch {
	case bytes.HasPrefix(raw, []byte("%PDF-")):
		c.Format = "pdf"
		if c.admit("pdf") {
			b.pdf(raw)
		}
	case bytes.HasPrefix(raw, []byte{'P', 'K', 3, 4}):
		c.Format = "office"
		b.office(raw)
	case bytes.HasPrefix(raw, []byte{137, 80, 78, 71, 13, 10, 26, 10}) || bytes.HasPrefix(raw, []byte{255, 216, 255}):
		c.Format = "image"
		if c.admit("image") {
			b.begin(1)
			b.c.Inventory.Pictures++
			before := b.issues
			b.picture(raw, "그림 1")
			b.checked(0, before)
		}
	case ext == ".pdf" || ext == ".docx" || ext == ".hwpx" || ext == ".xlsx" || ext == ".pptx" || ext == ".hwp" || ext == ".doc" || ext == ".ppt" || ext == ".xls" || ext == ".png" || ext == ".jpg" || ext == ".jpeg":
		b.missing("지원하지 않거나 손상된 문서")
	case !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0:
		b.missing("UTF-8 텍스트 또는 지원 문서 필요")
	default:
		if !c.admit("text") {
			return nil
		}
		if len(raw) > active.Text*mib {
			c.outside("scope_text", len(raw), active.Text*mib, "bytes")
			return nil
		}
		text := string(raw)
		if strings.TrimSpace(text) == "" {
			b.missing("내용이 없는 문서")
			return nil
		}
		if strings.Count(text, "\f") > 50000 {
			b.missing("페이지 구분 5만 개 초과")
			return nil
		}
		b.begin(strings.Count(text, "\f") + 1)
		for i, s := range strings.SplitAfter(text, "\f") {
			before := b.issues
			b.add(s, fmt.Sprintf("%d쪽", i+1))
			b.checked(i, before)
		}
		b.additionalViews(text, ext)
	}
	if ext == ".pdf" || ext == ".docx" || ext == ".pptx" || ext == ".xlsx" || ext == ".hwpx" {
		if c.Format != strings.TrimPrefix(ext, ".") {
			b.missing("확장자와 실제 문서 형식 불일치")
		}
	}
	b.detectFragments()
	return b.doc
}
func (b *builder) office(raw []byte) {
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(z.File) > 10000 {
		b.missing("압축 문서 오류 또는 구성 요소 1만 개 초과")
		return
	}
	b.c.PartsTotal = len(z.File)
	b.begin(len(z.File))
	has := map[string]bool{}
	for _, file := range z.File {
		n := strings.ToLower(file.Name)
		if has[n] {
			b.missing("중복된 구성 요소")
		}
		has[n] = true
	}
	roots := 0
	for _, n := range []string{"word/document.xml", "contents/section0.xml", "ppt/slides/slide1.xml", "xl/workbook.xml"} {
		if has[n] {
			roots++
		}
	}
	if roots > 1 {
		b.missing("압축 문서 안에 다른 형식의 본문이 함께 있음")
	}
	switch {
	case has["word/document.xml"]:
		b.c.Format = "docx"
	case has["contents/section0.xml"]:
		b.c.Format = "hwpx"
	case has["ppt/slides/slide1.xml"]:
		b.c.Format = "pptx"
	case has["xl/workbook.xml"]:
		b.c.Format = "xlsx"
	default:
		b.missing("지원하지 않는 압축 문서")
		return
	}
	if !b.c.admit(b.c.Format) {
		return
	}
	budget := int64(128 << 20)
	for i, file := range z.File {
		if b.c.Exclusion != nil || budget < 0 {
			break
		}
		name := strings.ToLower(file.Name)
		if strings.HasSuffix(name, "/") {
			if !structuralDirectory(file) {
				b.unsupported(i, "디렉터리로 표시된 압축 항목에 데이터 존재")
				continue
			}
			b.c.PartsIgnored++
			b.mark(i, 'N')
			continue
		}
		if strings.Contains(name, "embeddings/") || strings.HasSuffix(name, ".bin") || strings.Contains(name, "activex/") {
			b.unsupported(i, "삽입 문서 또는 바이너리 있음")
			continue
		}
		p := path.Ext(name)
		pic := p == ".png" || p == ".jpg" || p == ".jpeg"
		if strings.Contains(name, "/media/") || strings.HasPrefix(name, "bindata/") {
			if !pic {
				b.unsupported(i, "지원하지 않는 미디어")
				continue
			}
		}
		xmlPart := p == ".xml" || p == ".rels" || p == ".hpf" || p == ".vml"
		preview := name == "preview/prvtext.txt"
		mime := name == "mimetype" && b.c.Format == "hwpx"
		if !xmlPart && !pic && !preview && !mime {
			b.unsupported(i, "검사하지 못한 압축 구성 요소")
			continue
		}
		before := b.issues
		b.readArchiveEntry(file, name, pic, preview, mime, &budget)
		b.checked(i, before)
	}
	if b.c.Format == "xlsx" {
		b.missing("시트 값과 공용 문자열 검사 · 셀 참조 및 수식 결과 검증 필요")
	}
}

func (b *builder) readArchiveEntry(file *zip.File, name string, pic, preview, mime bool, budget *int64) {
	if pic {
		b.c.Inventory.Pictures++
		if !b.c.imageBudget() {
			return
		}
	}
	if file.UncompressedSize64 > uint64(*budget) {
		b.missing("압축 해제 한도 128 MiB 초과")
		return
	}
	fd, err := file.Open()
	if err != nil {
		b.missing("압축 항목 열기 실패")
		return
	}
	buf, err := io.ReadAll(io.LimitReader(fd, *budget+1))
	closeErr := fd.Close()
	*budget -= int64(len(buf))
	if *budget < 0 || err != nil || closeErr != nil || uint64(len(buf)) != file.UncompressedSize64 {
		b.missing("압축 무결성 또는 크기 오류")
		return
	}
	b.c.PartsOpened++
	switch {
	case mime:
		if strings.TrimSpace(string(buf)) != "application/hwp+zip" {
			b.missing("문서 형식 선언 불일치")
		}
	case preview:
		b.add(string(buf), name)
	case pic:
		b.picture(buf, name)
	default:
		s, err := extractXML(buf)
		if err != nil {
			b.missing("XML 판독 실패")
		}
		if strings.TrimSpace(s) != "" {
			b.add(s, name)
		}
	}
}

// Include descriptive values and potential identifiers even in vendor
// attributes. Exclude fixed namespace URIs, style IDs and dimensions.
func attributeText(a xml.Attr) (string, error) {
	value := a.Value
	if value == "" || a.Name.Space == "xmlns" || a.Name.Local == "xmlns" {
		return "", nil
	}
	key := strings.ToLower(a.Name.Local)
	switch key {
	case "target", "href", "address":
		if strings.Contains(value, "%") {
			decoded, e := url.PathUnescape(value)
			if e != nil {
				return value, e
			}
			if decoded != value {
				return value + "\n" + decoded, nil
			}
		}
		return value, nil
	case "descr", "alt", "title", "name", "author", "tooltip", "email", "subject", "description", "initials", "text", "value", "caption":
		return value, nil
	}
	if strings.Contains(value, "@") || strings.IndexFunc(value, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) >= 0 || idsRE.MatchString(value) || passport.MatchString(value) || stamp.MatchString(value) || hidden.MatchString(value) {
		return value, nil
	}
	return "", nil
}

func extractXML(raw []byte) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var t strings.Builder
	depth, roots := 0, 0
	for {
		v, e := dec.Token()
		if e == io.EOF {
			if depth != 0 || roots != 1 {
				return t.String(), errors.New("malformed xml")
			}
			return t.String(), nil
		}
		if e != nil {
			return t.String(), e
		}
		switch el := v.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				roots++
			}
			if depth > 256 {
				return t.String(), errors.New("depth limit")
			}
			switch el.Name.Local {
			case "br", "cr", "lineBreak", "tab", "tabChar":
				t.WriteByte('\n')
			}
			for _, a := range el.Attr {
				value, err := attributeText(a)
				if err != nil {
					return t.String(), err
				}
				if value != "" {
					t.WriteString(value)
					t.WriteByte('\n')
				}
			}
		case xml.Directive:
			return t.String(), errors.New("unsupported XML directive")
		case xml.Comment:
			if len(el) > 0 {
				t.WriteByte('\n')
				t.Write(el)
				t.WriteByte('\n')
			}
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(el)) > 0 {
				return t.String(), errors.New("text outside root")
			}
			if len(bytes.TrimSpace(el)) > 0 || len(el) <= 2 {
				t.Write(el)
			}
		case xml.EndElement:
			depth--
			switch el.Name.Local {
			case "p", "tc", "tr", "row", "c", "si", "v", "f", "para", "tbl", "txBody":
				t.WriteByte('\n')
			}
		}
	}
}

// Archives may store a genuine empty directory as a short, deflated
// end marker. Never discard a directory value merely by its trailing slash.
func structuralDirectory(f *zip.File) bool {
	if f.UncompressedSize64 != 0 || f.CRC32 != 0 || f.Flags&1 != 0 {
		return false
	}
	if f.Method == zip.Store {
		return f.CompressedSize64 == 0
	}
	if f.Method != zip.Deflate || f.CompressedSize64 > 128 {
		return false
	}
	fd, e := f.OpenRaw()
	if e != nil {
		return false
	}
	raw, e := io.ReadAll(io.LimitReader(fd, 129))
	if e != nil || len(raw) != int(f.CompressedSize64) {
		return false
	}
	r := bytes.NewReader(raw)
	z := flate.NewReader(r)
	one, e := io.ReadAll(io.LimitReader(z, 1))
	return z.Close() == nil && e == nil && len(one) == 0 && r.Len() == 0
}
