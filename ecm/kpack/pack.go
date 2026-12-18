package kpack

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
)

// The same asset manifest is compiled into the scanner and consumer.
// The pins check consistency between the two binaries, not the issuer's identity.
//
//go:embed manifest.json
var manifest []byte

type asset struct{ Version, SHA256 string }

var assets = func() map[string]asset {
	var a map[string]asset
	if json.Unmarshal(manifest, &a) != nil {
		panic("invalid knowledge manifest")
	}
	return a
}()

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func Verified(name string, b []byte) bool {
	a, ok := assets[name]
	return ok && a.Version != "" && a.SHA256 == hash(b)
}

func Mode(agency string, base bool) string {
	if base && agency != "" {
		return ""
	}
	if base {
		return "base-diagnostic"
	}
	if agency != "" {
		return "common+agency"
	}
	return "common"
}

// Include only the pins used by this particular configuration.
func ID(agency string, base bool) string {
	m := Mode(agency, base)
	if m == "" {
		return ""
	}
	parts := []string{"relations-v3", m, agency, "knowledge.json", "impact.json"}
	if !base {
		parts = append(parts, "meaning.json", "shared37.json")
	}
	if agency != "" {
		parts = append(parts, "graph.json.gz")
	}
	for _, name := range parts[3:] {
		a := assets[name]
		if a.Version == "" || len(a.SHA256) != 64 {
			panic("missing knowledge asset")
		}
		parts = append(parts, a.Version, a.SHA256)
	}
	b, _ := json.Marshal(parts)
	return hash(b)
}

type Receipt struct {
	Mode     string   `json:"mode"`
	ID       string   `json:"id"`
	Base     int      `json:"base_rules"`
	Shared   int      `json:"common_hints"`
	Topics   int      `json:"meaning_topics"`
	Local    int      `json:"agency_rows"`
	Units    int      `json:"read_units"`
	Findings []string `json:"finding_codes,omitempty"`
}

func (r *Receipt) Valid(agency string, base bool, units int) bool {
	if r == nil || units < 1 || r.Units != units || r.Mode == "" || r.Mode != Mode(agency, base) || r.ID != ID(agency, base) || r.Base != 9 {
		return false
	}
	if base {
		return r.Shared == 0 && r.Topics == 0 && r.Local == 0 && len(r.Findings) == 0
	}
	if r.Shared != 23 {
		return false
	}
	if agency == "" {
		return r.Topics == r.Shared && r.Local == 0
	}
	return r.Topics == 29 && r.Local > 0
}
