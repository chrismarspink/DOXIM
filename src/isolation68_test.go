//go:build windows && amd64

package main

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSnapshotIsolation(t *testing.T) {
	// Use the packaged models, not a fake. None of the legacy policy inputs
	// below is part of the grade-only protocol.
	var err error
	root, err = filepath.Abs("../engine")
	if err != nil {
		t.Fatal(err)
	}
	mode, aiMode, workers, gradeOnly = "all", "full", 4, true
	if err = limits68(); err != nil {
		t.Fatal(err)
	}
	validate()
	loadKnowledge()
	setup()
	initNer()
	examples, err := os.ReadFile("../examples/sample.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	cases := strings.Split(strings.TrimSpace(string(examples)), "\n")
	if len(cases) != 3 {
		t.Fatal("missing regression fixtures")
	}
	for i, line := range cases {
		raw, err := decodeLine([]byte(line))
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(raw)
		var first report68
		for k := 0; k < 12; k++ {
			usage = []string{"archive", "export"}[k%2]
			zone = []string{"C", "S", "O"}[(k/2)%3]
			if k < 6 {
				delete(approved, hash)
			} else {
				approved[hash] = time.Now().Add(time.Hour).Unix()
			}
			if registeredBytes(raw, Coverage{Format: "text"}) != (k >= 6) {
				t.Fatal("fixture did not switch state")
			}
			d := inspect(raw, false, ".txt")
			if d.Enforcement.Decision != "" || d.Handling != nil || d.Approval || d.Release {
				t.Fatal("unexpected operational decision")
			}
			got := makeReport68(d)
			if !got.Complete || got.Grade == nil || *got.Grade != []string{"O", "C", "S"}[i] || got.Observed == "" || got.Source == "" {
				t.Fatalf("case %d / %d: %+v", i, k, got)
			}
			got.Observed = ""
			got.Micros = 0
			if k == 0 {
				first = got
			} else if !reflect.DeepEqual(got, first) {
				t.Fatalf("grade or reasons changed %d/%d", i, k)
			}
		}
	}
	for _, key := range []string{"approved", "recipient", "published", "zone", "transfer", "storage", "protection", "grade"} {
		b, _ := json.Marshal(map[string]string{"text": "동일한 사본", key: "yes"})
		if _, err := decodeLine(b); err == nil {
			t.Fatalf("unexpected input accepted: %s", key)
		}
	}
	blank := makeReport68(inspect([]byte{}, false, ".txt"))
	if blank.Complete || blank.Grade != nil {
		t.Fatal("empty document classified")
	}
	outside := makeReport68(inspect([]byte("unread"), false, ".exe"))
	if outside.Status != "OUT_OF_SCOPE" || outside.Grade != nil {
		t.Fatal("unsupported format classified")
	}
	t.Log("3 samples x 12 scenarios. 8 forbidden input keys. 2 unreadable/out-of-scope cases.")
}
