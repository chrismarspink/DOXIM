package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"doxim.local/ecm/coverage"
	"doxim.local/ecm/guard"
	"doxim.local/ecm/kpack"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"golang.org/x/text/unicode/norm"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

var root string
var workers int
var mode, agency string

const maxText = 20 << 20
const maxExtract = 80 << 20
const maxJSON = 6*maxText + 4096

var aiMode string

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func read(name string) []byte     { b, e := os.ReadFile(filepath.Join(root, name)); check(e); return b }
func encode(v any) []byte         { b, e := json.Marshal(v); check(e); return b }
func decode(name string, dst any) { check(json.Unmarshal(read(name), dst)) }
func inferenceThreads() int       { return workers }

//go:embed sums.json
var sums []byte

func validate() {
	var m map[string]string
	check(json.Unmarshal(bytes.TrimPrefix(sums, []byte{239, 187, 191}), &m))
	for name, want := range m {
		if name == "pdfium.dll" && !active.allows("pdf") || active.Images == 0 && (name == "det.onnx" || name == "rec.onnx" || name == "chars.json") {
			continue
		}
		if mode == "off" && (name == "labels.json" || name == "model_int8.onnx") {
			continue
		}
		if fmt.Sprintf("%x", sha256.Sum256(read(name))) != want {
			panic("asset mismatch: " + name)
		}
	}
}

type Decision struct {
	snapshot                         snapshot68
	Projection                       *projection `json:"risk_projection,omitempty"`
	protectionPeak                   string
	openVeto                         bool
	Knowledge                        *kpack.Receipt `json:"knowledge,omitempty"`
	Parts                            *guard.Proof   `json:"protective_scope,omitempty"`
	publicBasis                      string
	support                          supportSignals
	transferFlags                    []string
	Enforcement                      Enforcement `json:"-"`
	fingerprint                      string
	Report                           *EvidenceReport  `json:"assessment"`
	Product                          string           `json:"product"`
	Version                          string           `json:"version"`
	ScopeID                          string           `json:"scope_id"`
	Stage                            string           `json:"route_reason"`
	LimitType                        string           `json:"constraint,omitempty"`
	Ko                               *KelEvidence     `json:"koelectra,omitempty"`
	ScopeLine                        int              `json:"scope_line,omitempty"`
	Impact                           []Impact         `json:"impact,omitempty"`
	PublicationGap                   *releaseGap      `json:"publication_gap,omitempty"`
	Notices                          []publicRelation `json:"publication_relations,omitempty"`
	OpenEvidence                     string           `json:"open_evidence,omitempty"`
	TrialGrade                       string           `json:"archive_trial,omitempty"`
	trialOK, deferPossible, softStop bool
	Handling                         *Handling `json:"handling,omitempty"`
	contextType                      string
	highConcern                      bool
	unboundProtection                bool
	Trace                            *TraceState `json:"trace,omitempty"`
	Review                           *Review     `json:"review,omitempty"`
	guard                            contextGuard
	safeProof                        bool
	Route                            string       `json:"route,omitempty"`
	Use                              string       `json:"use,omitempty"`
	HoldReason                       string       `json:"hold_reason,omitempty"`
	Approval                         bool         `json:"matched_approval,omitempty"`
	Signal                           *Diagnostics `json:"signal,omitempty"`
	Coverage                         Coverage     `json:"coverage"`
	Links                            []Link       `json:"links,omitempty"`
	Candidate                        string       `json:"candidate"`
	Disposition                      string       `json:"disposition"`
	Release                          bool         `json:"release"`
	Explanation                      []string     `json:"why"`
	Model                            string       `json:"model"`
	NER                              bool         `json:"ner"`
	InferenceUS                      int64        `json:"elapsed_us"`
}

func pending(why string) Decision {
	d := Decision{Explanation: []string{why}}
	d.nominate("REVIEW")
	return d
}

type Coverage struct {
	Inventory       coverage.Inventory `json:"inventory"`
	PartsTotal      int                `json:"archive_entries,omitempty"`
	PartsIgnored    int                `json:"non_content_entries,omitempty"`
	PartsOpened     int                `json:"opened_entries,omitempty"`
	PagesTotal      int                `json:"pdf_pages,omitempty"`
	PagesAttempted  int                `json:"pdf_pages_attempted,omitempty"`
	Metadata        int                `json:"metadata_fields,omitempty"`
	Decoded         int                `json:"extra_decoded_bytes,omitempty"`
	FragmentWarning bool               `json:"split_identifier,omitempty"`

	matchedCopy      bool
	Exclusion        *LimitHit `json:"exclusion,omitempty"`
	RecognizedImages int       `json:"recognized_images,omitempty"`
	TruncatedImages  int       `json:"truncated_images,omitempty"`
	OCRStatus        string    `json:"ocr_status,omitempty"`
	FailedImages     int       `json:"failed_images,omitempty"`
	BlankImages      int       `json:"no_text_images,omitempty"`

	Boxes     int `json:"ocr_boxes,omitempty"`
	Retries   int `json:"retried,omitempty"`
	Changed   int `json:"changed,omitempty"`
	Uncertain int `json:"unresolved,omitempty"`

	fullPrivacy    bool
	Format         string   `json:"format"`
	Bytes          int      `json:"input_bytes"`
	Text           int      `json:"text_bytes"`
	Scanned        int      `json:"scanned_bytes"`
	Units          int      `json:"units"`
	Read           int      `json:"read_units"`
	SourceComplete bool     `json:"source_complete"`
	RulesComplete  bool     `json:"rules_complete"`
	AIRequested    string   `json:"ai_mode"`
	NERRequested   string   `json:"ner_mode"`
	Windows        int      `json:"windows"`
	AIWindows      int      `json:"model_windows"`
	NERWindows     int      `json:"ner_windows"`
	Cached         int      `json:"cache_hits"`
	KoRuns         int      `json:"context_inferences,omitempty"`
	NERRuns        int      `json:"ner_inferences,omitempty"`
	FirstModels    int      `json:"first_model_windows,omitempty"`
	FirstRuns      int      `json:"first_context_inferences,omitempty"`
	FirstNerRuns   int      `json:"first_ner_inferences,omitempty"`
	Fallback       string   `json:"fallback_reason,omitempty"`
	Probe          bool     `json:"selection_probe,omitempty"`
	NotClassified  int      `json:"unscored_windows,omitempty"`
	ModelComplete  bool     `json:"model_complete"`
	NERComplete    bool     `json:"ner_complete"`
	LinkCount      int      `json:"links_found"`
	OCR            int      `json:"ocr_units"`
	Warnings       []string `json:"warnings,omitempty"`
}

func (c *Coverage) warn(msg string) {
	for _, x := range c.Warnings {
		if msg == x {
			return
		}
	}
	if len(c.Warnings) < 12 {
		c.Warnings = append(c.Warnings, msg)
	}
}
func one(raw []byte, batch bool) (d Decision) { return inspect(raw, batch, "") }
func decodeLine(raw []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	err := errors.New("JSONL은 text 한 항목만 허용합니다")
	if x, e := dec.Token(); e != nil || x != json.Delim('{') {
		return nil, err
	}
	if x, e := dec.Token(); e != nil || x != "text" {
		return nil, err
	}
	var text string
	if dec.Decode(&text) != nil || dec.More() {
		return nil, err
	}
	if x, e := dec.Token(); e != nil || x != json.Delim('}') || dec.Decode(new(any)) != io.EOF {
		return nil, err
	}
	return []byte(text), nil
}
func inspect(raw []byte, batch bool, ext string) (d Decision) {
	start := time.Now()
	c := Coverage{Probe: focusProbe, Bytes: len(raw), Format: "text", AIRequested: aiMode, NERRequested: mode}
	var fingerprint string
	defer func() {
		if recover() != nil {
			d = pending("검사 실패 · 원본과 실행 환경 확인 필요")
			c.SourceComplete = false
			c.warn("검사 중 오류")
		}
		d.InferenceUS = time.Since(start).Microseconds()
		if c.Exclusion == nil {
			c.finishOCR45()
		}
		d.Coverage = c
		d.fingerprint = fingerprint
		if gradeOnly {
			return
		}
		d.identify()
		d.checkpoint("coverage")
		finishHandling(&d, c)
		d.checkpoint("handling")
		d.applyPolicy()
		d.checkpoint("policy")
		attachReview(&d, raw, c)
		d.checkpoint("report")
	}()
	source := raw
	raw = bytes.TrimPrefix(raw, []byte{239, 187, 191})
	if !batch {
		c.Inventory.BOM = len(source) - len(raw)
	}
	if batch {
		if !utf8.Valid(raw) {
			return pending("JSONL 인코딩 오류")
		}
		t, err := decodeLine(raw)
		if err != nil {
			return pending(err.Error())
		}
		raw = t
		source = t
		c.Bytes = len(t)
		c.Format = "jsonl"
		ext = ""
	}
	if !utf8.Valid(raw) && batch {
		return pending("JSONL 손상")
	}
	if c.Bytes > active.File*mib {
		c.outside("scope_file", c.Bytes, active.File*mib, "bytes")
		return excluded(c)
	}
	fingerprint = digestSource(source)
	if unsupported(ext) {
		c.outside("scope_format", 0, 0, "other")
		return excluded(c)
	}
	doc := parseDocument(raw, ext, &c)
	c.finishOCR45()
	c.Units = len(doc)
	if c.Exclusion != nil {
		return excluded(c)
	}
	if c.Text == 0 {
		c.SourceComplete = false
		c.warn("판독 가능한 본문 없음")
		return pending("미검사 · 본문 없음 또는 판독 실패")
	}
	c.matchedCopy = !gradeOnly && registeredBytes(source, c)
	c.fullPrivacy = mode == "auto" && c.matchedCopy
	d = decide(doc, &c)
	if c.SourceComplete && !c.totals().Valid(c.Text, c.OCR) {
		c.SourceComplete = false
		c.warn("원본 구성요소와 실제 판독 내역 불일치")
	}
	// A separate protection-only pass operates on decoded parts, not raw containers.
	// Also record partial results for diagnosis. Only a complete, validated
	// scan may use them to support a grade. Never infer across unit boundaries.
	if c.Text > 0 {
		p := new(guard.Proof)
		binding := relationVeto(d.Knowledge)
		for _, u := range doc {
			n := norm.NFC.String(u.text)
			p.AddScoped(n, binding)
			p.Bytes += len(u.text) - len(n)
		}
		// Coverage is based on the exact extracted byte counts, before Unicode folding.
		d.Parts = p
	}
	if gradeOnly {
		finalize68(&d, d.Parts, c)
		return d
	}
	d.Route = queueHint(c)
	d.Use = usage
	d.confirmPublicationScope(doc)
	d.checkpoint("predicate")
	d.applyCopyFloor(c)
	d.checkpoint("protection")
	canVerify := !focusProbe && !baseDiagnostic && d.clearForCopy() && c.SourceComplete && c.RulesComplete && c.ModelComplete && c.Text > 0 && eligibleApproved(source, c)
	d.guard.apply(&d, &c, canVerify)
	d.checkpoint("contact")
	probe44(&d, source, c, doc)
	d.checkpoint("copy_check")
	d.fingerprint = fingerprint
	if !focusProbe {
		d.confirmCopy(source, c)
	}
	d.checkpoint("copy")
	if focusProbe {
		d.settle("REVIEW")
		if d.Candidate == "O" {
			d.nominate("REVIEW")
		}
		d.HoldReason = "selection_probe"
	}
	if !c.SourceComplete || !c.RulesComplete || !c.ModelComplete && aiMode == "full" || !c.NERComplete && mode == "all" {
		d.settle("REVIEW")
		if d.Candidate == "O" {
			d.nominate("REVIEW")
		}
		d.HoldReason = "incomplete"
		d.Explanation = append(d.Explanation, "완전 판독 미확인 · 공개 보류")
	}
	return
}

// Bounded JSONL reader. An oversized record cannot desynchronize the next record.
func processLines(in io.Reader, out *json.Encoder) error {
	r := bufio.NewReaderSize(in, 64<<10)
	var raw []byte
	over := false
	for {
		fragment, err := r.ReadSlice('\n')
		if !over && len(raw)+len(fragment) <= maxJSON {
			raw = append(raw, fragment...)
		} else {
			over = true
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil && err != io.EOF {
			return err
		}
		if len(raw) > 0 || over {
			var d Decision
			if over {
				d = pending("JSONL 인코딩 크기 초과 · 미검사")
			} else {
				d = one(raw, true)
			}
			if e := emit(out, d); e != nil {
				return e
			}
			raw = nil
			over = false
		}
		if err == io.EOF {
			return nil
		}
	}
}
func run() error {
	batch := flag.Bool("jsonl", false, "one JSON text per line")
	scope := flag.String("scope", "", "판정 범위 설정 JSON · 기본 실행 폴더 scope.json")
	file := flag.String("file", "", "local UTF-8 text path")
	flag.StringVar(&mode, "ner", "auto", "auto, all, off")
	flag.BoolVar(&baseDiagnostic, "base-only", false, "기본 규칙만 비교 · 진단 전용, 전송 불가")
	flag.StringVar(&agency, "agency", "", "기관명. 지정하지 않으면 기관별 세부 기준 미적용")
	flag.IntVar(&workers, "threads", 4, "CPU threads, 1 to 4")
	flag.BoolVar(&focusProbe, "focus-probe", false, "diagnostic only: selective KoELECTRA and full NER, never accepted as a product report")
	flag.StringVar(&aiMode, "ai", "full", "full or rules")
	policyFlags()
	reviewFlags()
	contextFlags()
	flags44()
	flag.BoolVar(&retryOCR, "ocr-retry", false, "retry uncertain text regions on the original raster")
	flag.StringVar(&evidencePath, "evidence-log", "", "새 파일에 모든 판정 근거 JSONL 저장")
	flag.BoolVar(&brief, "brief", false, "한 건의 한국어 요약")
	flag.Parse()
	if brief && *batch {
		return errors.New("-brief는 단건용입니다")
	}
	if e := validate44(); e != nil {
		return e
	}
	if !contextOK() {
		return errors.New("invalid archive context")
	}
	if e := initPolicy(); e != nil {
		return e
	}
	if register != "" && publishedList == "" {
		fmt.Fprintln(os.Stderr, "공개본 대조 목록 없음 · O 확정 보류")
	}
	if focusProbe && (aiMode != "full" || mode != "all" || baseDiagnostic || agency != "") {
		return errors.New("focus-probe requires -ner all, full AI, common profile")
	}
	if aiMode != "full" && aiMode != "rules" {
		return errors.New("invalid -ai mode")
	}
	if workers < 1 || workers > 4 || mode != "auto" && mode != "off" && mode != "all" || flag.NArg() > 0 {
		return errors.New("invalid arguments")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	root = filepath.Dir(exe)
	if e := configure(*scope); e != nil {
		return e
	}
	validate()
	loadKnowledge()
	setup()
	if mode == "all" {
		initNer()
	}
	in := os.Stdin
	if *file != "" {
		in, e = os.Open(*file)
		if e != nil {
			return e
		}
		defer in.Close()
	}
	if err := openEvidenceLog(); err != nil {
		return err
	}
	if evidenceFile != nil {
		defer evidenceFile.Close()
	}
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	if !*batch {
		if *file != "" {
			if info, e := in.Stat(); e == nil && info.Size() > int64(active.File*mib) {
				return emit(out, oversized(int(info.Size()), "file"))
			}
		}
		raw, err := io.ReadAll(io.LimitReader(in, int64(active.File*mib+1)))
		if err != nil {
			return err
		}
		return emit(out, inspect(raw, false, strings.ToLower(filepath.Ext(*file))))
	}
	return processLines(in, out)
}
func main() {
	defer func() {
		if x := recover(); x != nil {
			fmt.Fprintln(os.Stderr, "시작 실패. 실행 자산·기관 설정 확인 필요", x)
			os.Exit(1)
		}
	}()
	if err := classifyMain68(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
