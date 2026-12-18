package content

import "testing"

func TestDecisions(t *testing.T) {
	for _, tc := range []struct {
		name string
		x    Evidence
		want string
	}{
		{"unread", Evidence{Restricted: true}, ""},
		{"restriction", Evidence{Complete: true, Ko: "O", Model: "O", DualO: true, Guide: true, Restricted: true}, "C"},
		{"personal", Evidence{Complete: true, Specific: true, Public: true, Guide: true}, "S"},
		{"guide", Evidence{Complete: true, Guide: true, DualO: true, Ko: "O", Model: "O"}, "O"},
		{"conflict", Evidence{Complete: true, Conflict: true, Guide: true, DualO: true, Ko: "O", Model: "O"}, ""},
		{"weak_cue", Evidence{Complete: true, CueS: true}, ""},
		{"model_alone", Evidence{Complete: true, Ko: "O", Model: "O", DualO: true}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Evaluate(tc.x).Grade; got != tc.want {
				t.Fatalf("want %q, got %q", tc.want, got)
			}
		})
	}
}
