package main

import (
	"doxim.local/ecm/guard"
	"doxim.local/go/content"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var gradeOnly bool

type snapshot68 struct {
	Evidence content.Evidence
	Roles    roles68
}

func grade68(s string) string {
	if s == "C" || s == "S" || s == "O" {
		return s
	}
	return ""
}
func observed68(f *Facts, a *batchState, c *Coverage, doc []Unit) Decision {
	var d Decision
	d.collectSupport(f, a)
	receipt := pack
	receipt.Units = f.knowledgeUnits
	for _, id := range d.support.Rules {
		if strings.HasPrefix(id, "shared:") || strings.HasPrefix(id, "supplement:") {
			receipt.Findings = append(receipt.Findings, id)
		}
	}
	d.Knowledge = &receipt
	if !receipt.Valid(agency, baseDiagnostic, c.Units) {
		c.RulesComplete = false
	}
	q := f.flags
	s := scanRoles68(doc)
	softPhone := q.sCue && s.guide && contactMethodOnly68(doc)
	x := content.Evidence{
		Ko: grade68(a.kel.Grade), Model: grade68(a.strongest), HardC: f.C || q.cProof, HardS: f.S || q.sProof,
		CueC: q.cCue || f.localC, CueS: (q.sCue && !softPhone) || f.localS, Private: a.hit || f.seen["PII"] || f.seen["PASSPORT"],
		Risk: f.risk || f.uncertain, Block: f.block || s.adverse, Objection: q.objection || q.revoked,
		Mixed:  d.support.Multi || d.support.Attachment || s.ambiguous,
		Public: d.support.Public, DualO: a.allDualO && a.anyO && a.bestO >= .90,
		Conflict: f.conflict || q.revoked, Weak: a.weak || a.miss, Unknown: a.unknown,
		Restricted: s.explicit, Specific: s.individual, Guide: s.guide, Ambiguous: s.ambiguous}
	if !x.Conflict && !x.Weak && !x.Unknown {
		if x.HardC || a.dualC && q.cCue && !f.public {
			x.Base = "C"
		} else if x.HardS || a.dualS && q.sCue && !q.cCue && !f.public && !a.anyC {
			x.Base = "S"
		}
	}
	d.snapshot = snapshot68{Evidence: x, Roles: s}
	return d
}
func finalize68(d *Decision, p *guard.Proof, c Coverage) {
	x := &d.snapshot.Evidence
	x.Complete = c.Exclusion == nil && c.Text > 0 && c.Scanned == c.Text && c.SourceComplete && c.ModelComplete && c.RulesComplete && c.NERComplete && c.Read == c.Units && !c.rasterProblem() && p != nil && p.Consistent(c.Text, c.Units)
	if !x.Complete {
		return
	}
	x.HardC = x.HardC || p.Grade == "C" || p.Assertion.Grade() == "C"
	x.HardS = x.HardS || p.Grade == "S" || p.Assertion.Grade() == "S"
	x.CueC = x.CueC || p.HintGrade == "C" || p.HighRisk
	x.CueS = x.CueS || p.HintGrade == "S"
	x.Mixed = x.Mixed || p.Ambiguous || p.ScopeDoubt
	x.Block = x.Block || p.RestrictsOpen()
}

type report68 struct {
	Version    string   `json:"engine"`
	Source     string   `json:"sha256,omitempty"`
	Observed   string   `json:"observed_at"`
	Grade      *string  `json:"grade"`
	Status     string   `json:"status"`
	Suggestion string   `json:"ai_suggestion,omitempty"`
	Basis      []string `json:"basis"`
	Hints      []string `json:"protection,omitempty"`
	Unit       int      `json:"evidence_unit,omitempty"`
	Complete   bool     `json:"complete"`
	Bytes      int      `json:"text_bytes"`
	Scanned    int      `json:"scanned_bytes"`
	Units      int      `json:"units"`
	Read       int      `json:"read_units"`
	Micros     int64    `json:"elapsed_us"`
	Trial      any      `json:"trial,omitempty"`
}

func makeReport68(d Decision) report68 {
	x, s := d.snapshot.Evidence, d.snapshot.Roles
	c := d.Coverage
	// Only content facts determine the grade. Observations are added afterwards.
	choice := content.Evaluate(x)
	out := report68{Version: "DOXIM-P2.68", Source: d.fingerprint, Observed: time.Now().UTC().Format(time.RFC3339Nano), Status: "UNRESOLVED", Basis: []string{choice.Basis}, Suggestion: x.Ko, Complete: x.Complete, Scanned: c.Scanned, Bytes: c.Text, Read: c.Read, Units: c.Units, Micros: d.InferenceUS}
	if choice.Grade != "" {
		out.Grade = &choice.Grade
		out.Status = "CONTENT_ONLY"
	}
	if !x.Complete {
		out.Status = "INCOMPLETE"
		if c.Exclusion != nil {
			out.Status = "OUT_OF_SCOPE"
			out.Basis = []string{c.Exclusion.Code}
		}
	}
	if x.Complete {
		if x.Guide {
			out.Basis = append(out.Basis, "SERVICE_AND_ACCESS")
		}
		if s.purpose {
			out.Basis = append(out.Basis, "PURPOSE_EXPRESSION")
		}
		if s.individual || s.explicit {
			out.Unit = s.at
		}
		if d.Parts != nil && d.Parts.Grade != "" {
			out.Basis = append(out.Basis, d.Parts.Rule)
			if out.Unit == 0 {
				out.Unit = d.Parts.Unit
			}
		}
		if x.Private {
			out.Basis = append(out.Basis, "IDENTIFIER_OR_LINKED_ENTITY")
		}
	}
	if s.scheduled {
		out.Hints = append(out.Hints, "TIMING_MENTIONED")
	}
	if s.limited {
		out.Hints = append(out.Hints, "AUDIENCE_LIMIT_MENTIONED")
	}
	if x.Restricted {
		out.Hints = append(out.Hints, "DISTRIBUTION_RESTRICTION_MENTIONED")
	}
	if x.Private || x.Specific {
		out.Hints = append(out.Hints, "PERSONAL_CONTENT_MENTIONED")
	}
	out.Trial = trialDetails(x)
	return out
}
func classifyMain68() error {
	gradeOnly = true
	mode = "all"
	aiMode = "full"
	batch := flag.Bool("jsonl", false, "한 줄에 text 속성 하나")
	file := flag.String("file", "", "로컬 파일")
	flag.IntVar(&workers, "threads", 4, "CPU 1~4")
	flag.BoolVar(&retryOCR, "ocr-retry", false, "판독 불확실 영역 재확인")
	flag.Parse()
	if workers < 1 || workers > 4 || flag.NArg() != 0 {
		return fmt.Errorf("입력 옵션 오류")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	root = filepath.Dir(exe)
	if e := limits68(); e != nil {
		return e
	}
	validate()
	loadKnowledge()
	setup()
	initNer()
	in := os.Stdin
	if *file != "" {
		in, e = os.Open(*file)
		if e != nil {
			return e
		}
		defer in.Close()
	}
	out := json.NewEncoder(os.Stdout)
	if *batch {
		return processLines(in, out)
	}
	raw, e := io.ReadAll(io.LimitReader(in, int64(active.File*mib)+1))
	if e != nil {
		return e
	}
	return emit(out, inspect(raw, false, strings.ToLower(filepath.Ext(*file))))
}
