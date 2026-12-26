package course

import "testing"

func TestNormalizeDate(t *testing.T) {
	cases := map[string]string{
		"2026-09-04":                      "2026-09-04",
		"2026-09-04T00:00:00Z":            "2026-09-04",
		"2026-09-04T00:00:00+06:00":       "2026-09-04",
		"2026-09-04 00:00:00 +0600 +06":   "2026-09-04",
	}
	for in, want := range cases {
		got, err := NormalizeDate(in)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if got != want {
			t.Fatalf("%q: got %q want %q", in, got, want)
		}
	}
}
