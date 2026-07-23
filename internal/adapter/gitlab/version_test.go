package gitlab

import "testing"

func TestParseSemver(t *testing.T) {
	cases := map[string]semver{
		"glab 1.42.0 (2025-01-01)": {1, 42, 0},
		"glab version 2.0.5":       {2, 0, 5},
	}
	for in, want := range cases {
		got, ok := parseSemver(in)
		if !ok || got != want {
			t.Errorf("parseSemver(%q) = %v,%v want %v", in, got, ok, want)
		}
	}
	if _, ok := parseSemver("no version here"); ok {
		t.Error("expected parse failure")
	}
}

func TestAtLeast(t *testing.T) {
	min, _ := parseSemver(MinGlabVersion)
	if v, _ := parseSemver("1.39.9"); v.atLeast(min) {
		t.Error("1.39.9 should be below the minimum")
	}
	if v, _ := parseSemver("1.40.0"); !v.atLeast(min) {
		t.Error("1.40.0 should meet the minimum")
	}
	if v, _ := parseSemver("2.1.0"); !v.atLeast(min) {
		t.Error("2.1.0 should exceed the minimum")
	}
}

func TestMatrixExhaustiveCount(t *testing.T) {
	m := Matrix()
	if len(m) < 150 {
		t.Fatalf("expected the full leaf surface, got %d entries", len(m))
	}
	// Every entry must carry a note when partial or unsupported.
	for _, e := range m {
		if (e.Support == Partial || e.Support == Unsupported) && e.Note == "" {
			t.Errorf("%q is %s but undocumented", e.Command, e.Support)
		}
	}
}
