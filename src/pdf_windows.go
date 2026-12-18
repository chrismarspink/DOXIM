//go:build windows && amd64

package main

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var pdfDLL *syscall.DLL
var pdfFns = map[string]*syscall.Proc{}

func pdfCall(fn string, args ...uintptr) uintptr {
	p := pdfFns[fn]
	if p == nil {
		var err error
		p, err = pdfDLL.FindProc(fn)
		check(err)
		pdfFns[fn] = p
	}
	v, _, _ := p.Call(args...)
	return v
}
func (b *builder) pdf(src []byte) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if pdfDLL == nil {
		var err error
		pdfDLL, err = syscall.LoadDLL(filepath.Join(root, "pdfium.dll"))
		check(err)
		pdfCall("FPDF_InitLibrary")
	}
	var hold runtime.Pinner
	defer hold.Unpin()
	doc := pdfCall("FPDF_LoadMemDocument64", pin(&src[0], &hold), uintptr(len(src)), 0)
	if doc == 0 {
		b.missing("PDF 열기 실패 · 암호 또는 원본 확인")
		return
	}
	defer pdfCall("FPDF_CloseDocument", doc)
	n := int(int32(pdfCall("FPDF_GetPageCount", doc)))
	if n > active.Pages {
		b.c.outside("scope_pages", n, active.Pages, "pages")
		return
	}
	if n < 1 {
		b.missing("PDF 페이지 수 오류 또는 5만 쪽 초과")
		return
	}
	b.c.Inventory.Attachments = int(int32(pdfCall("FPDFDoc_GetAttachmentCount", doc)))
	if b.c.Inventory.Attachments != 0 {
		b.missing("PDF 내부 첨부 문서 별도 검사 필요")
	}
	b.c.PagesTotal = n
	b.begin(n)
	b.pdfMeta(doc)
	for i := 0; i < n; i++ {
		if b.c.Exclusion != nil {
			return
		}
		before := b.issues
		b.pdfPage(doc, i)
		b.checked(i, before)
		b.c.PagesAttempted++
	}
}
func (b *builder) pdfPage(doc uintptr, i int) {
	name := fmt.Sprintf("PDF %d쪽", i+1)
	defer func() {
		if recover() != nil {
			b.missing(name + " · 페이지 읽기 오류")
		}
	}()
	p := pdfCall("FPDF_LoadPage", doc, uintptr(i))
	if p == 0 {
		b.missing(name + " · 페이지 열기 실패")
		return
	}
	defer pdfCall("FPDF_ClosePage", p)
	var h runtime.Pinner
	defer h.Unpin()
	t := pdfCall("FPDFText_LoadPage", p)
	s := ""
	if t != 0 {
		defer pdfCall("FPDFText_ClosePage", t)
		count := int(int32(pdfCall("FPDFText_CountChars", t)))
		if count < 0 || count > maxExtract-b.c.Text {
			b.missing(name + " · 글자 추출 범위 초과")
			return
		}
		if count > 0 {
			a := make([]uint16, count+2)
			n := int(int32(pdfCall("FPDFText_GetText", t, 0, uintptr(count), pin(&a[0], &h))))
			if n < 1 || n > len(a) {
				b.missing(name + " · 문자 변환 실패")
			} else {
				if a[n-1] == 0 {
					n--
				}
				s = string(utf16.Decode(a[:n]))
				if n < count {
					b.missing(name + " · 유니코드 확인 필요")
				}
			}
		}
	} else {
		b.missing(name + " · 글자층 읽기 실패")
	}
	render := strings.TrimSpace(s) == "" || strings.ContainsAny(s, "□\uFFFD")
	var direct strings.Builder
	objects := int(int32(pdfCall("FPDFPage_CountObjects", p)))
	if objects < 0 || objects > 200000 {
		b.missing(name + " · PDF 개체 검사 실패")
		render = true
	} else {
		for j := 0; j < objects; j++ {
			o := pdfCall("FPDFPage_GetObject", p, uintptr(j))
			if o == 0 {
				b.missing(name + " · 일부 개체 확인 불가")
				continue
			}
			switch pdfCall("FPDFPageObj_GetType", o) {
			case 3:
				b.c.Inventory.Pictures++
				render = true
				if !b.c.imageBudget() {
					return
				}
				if fragment := b.embedded(o, objects == 1 && strings.TrimSpace(s) == ""); strings.TrimSpace(fragment) != "" {
					direct.WriteString("\n" + fragment)
				} else {
					b.missing("내장 그림 자체의 판독 미확인")
				}
			case 5:
				b.c.Inventory.Forms++
				render = true
			case 0:
				b.missing("알 수 없는 PDF 개체")
			}
		}
	}
	countAnnot := int(int32(pdfCall("FPDFPage_GetAnnotCount", p)))
	if countAnnot != 0 {
		b.c.Inventory.Annotations += countAnnot
		render = true
		b.missing("주석 및 대화형 폼 확인 필요")
	}
	if render {
		b.c.Inventory.Renders++
		if !b.c.imageBudget() {
			return
		}
		if extra := b.render(p); len(extra) > 0 {
			s += "\n" + extra
		} else {
			b.missing("PDF 페이지 이미지 판독 미확인")
		}
	}
	s += direct.String()
	if strings.TrimSpace(s) == "" {
		b.missing(name + " · 판독된 글자 없음")
	}
	b.add(s, name)
}
func (b *builder) render(page uintptr) string {
	var buf [4]float32
	var h runtime.Pinner
	defer h.Unpin()
	if pdfCall("FPDF_GetPageBoundingBox", page, pin(&buf[0], &h)) == 0 {
		b.missing("PDF 크기 정보 오류")
		return ""
	}
	x, y := math.Abs(float64(buf[2]-buf[0])), math.Abs(float64(buf[3]-buf[1]))
	if !(x > 0 && y > 0) {
		b.missing("PDF 크기 정보 오류")
		return ""
	}
	if pdfCall("FPDFPage_GetRotation", page)%2 == 1 {
		x, y = y, x
	}
	k := min(2.4, 1920/max(x, y))
	w, ht := max(32, int(math.Round(k*x/32))*32), max(32, int(math.Round(k*y/32))*32)
	if w > 2048 || ht > 2048 {
		b.missing("PDF 렌더링 불가")
		return ""
	}
	pix := make([]byte, w*ht*4)
	for i := range pix {
		pix[i] = 255
	}
	bm := pdfCall("FPDFBitmap_CreateEx", uintptr(w), uintptr(ht), 4, pin(&pix[0], &h), uintptr(w*4))
	if bm == 0 {
		b.missing("PDF 화면 복원 실패")
		return ""
	}
	defer pdfCall("FPDFBitmap_Destroy", bm)
	pdfCall("FPDF_RenderPageBitmap", bm, page, 0, 0, uintptr(w), uintptr(ht), 1|8)
	gray := make([]byte, w*ht)
	for i := range gray {
		p := pix[4*i : 4*i+4]
		gray[i] = byte((int(p[0])*29 + int(p[1])*150 + int(p[2])*77) >> 8)
	}
	return b.ocr(gray, w, ht)
}

// Read embedded rasters at their own resolution as well as the composed page.
// Keeping both views avoids missing a stamp shrunk by page scaling.
func (b *builder) embedded(obj uintptr, scan bool) string {
	var w0, h0 uint32
	var hold runtime.Pinner
	defer hold.Unpin()
	if pdfCall("FPDFImageObj_GetImagePixelSize", obj, pin(&w0, &hold), pin(&h0, &hold)) != 0 && w0 > 0 && h0 > 0 && !b.c.raster(int(w0), int(h0), scan) {
		return ""
	}
	bm := pdfCall("FPDFImageObj_GetBitmap", obj)
	if bm == 0 {
		return ""
	}
	defer pdfCall("FPDFBitmap_Destroy", bm)
	dim := func(fn string) int { return int(int32(pdfCall(fn, bm))) }
	w, h, stride, fmtID := dim("FPDFBitmap_GetWidth"), dim("FPDFBitmap_GetHeight"), dim("FPDFBitmap_GetStride"), dim("FPDFBitmap_GetFormat")
	if w > 0 && h > 0 && !b.c.raster(w, h, scan) {
		return ""
	}
	depth := map[int]int{1: 1, 2: 3, 3: 4, 4: 4}[fmtID]
	if w < 1 || h < 1 || w > 40000 || h > 40000 || depth == 0 || stride < w*depth || stride > 400000 || h*stride > 160000000 {
		return ""
	}
	p := pdfCall("FPDFBitmap_GetBuffer", bm)
	if p == 0 {
		return ""
	}
	pix := unsafe.Slice((*byte)(unsafe.Pointer(p)), h*stride)
	k := min(1., 2000./float64(max(w, h)))
	W := max(32, int(math.Round(k*float64(w)/32))*32)
	H := max(32, int(math.Round(k*float64(h)/32))*32)
	gray := make([]byte, W*H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			pos := y*h/H*stride + x*w/W*depth
			if depth == 1 {
				gray[y*W+x] = pix[pos]
			} else {
				gray[y*W+x] = byte((int(pix[pos])*29 + int(pix[pos+1])*150 + int(pix[pos+2])*77) >> 8)
			}
		}
	}
	return b.ocr(gray, W, H)
}

// PDFium returns a byte count, including a UTF-16 terminator.
// Metadata is a separate inspection unit and never counts as a read page.
func (b *builder) pdfMeta(doc uintptr) {
	var h runtime.Pinner
	defer h.Unpin()
	for _, k := range []string{"Title", "Author", "Subject", "Keywords", "Creator", "Producer", "CreationDate", "ModDate"} {
		tag := append([]byte(k), 0)
		key := pin(&tag[0], &h)
		n := pdfCall("FPDF_GetMetaText", doc, key, 0, 0)
		if n <= 2 {
			continue
		}
		if n > 1<<20 || n%2 != 0 {
			b.missing("PDF 문서 속성 범위 초과")
			continue
		}
		buf := make([]uint16, n/2)
		if pdfCall("FPDF_GetMetaText", doc, key, pin(&buf[0], &h), n) != n || buf[len(buf)-1] != 0 {
			b.missing("PDF 문서 속성 판독 실패")
			continue
		}
		s := string(utf16.Decode(buf[:len(buf)-1]))
		if strings.TrimSpace(s) != "" {
			b.add(s, "PDF 속성 "+k)
			b.c.Metadata++
		}
	}
}
