package utils

import "testing"

func TestDateOnlyPtr(t *testing.T) {
	rfc := "2026-09-04T00:00:00+06:00"
	got := DateOnlyPtr(&rfc)
	if got == nil || *got != "2026-09-04" {
		t.Fatalf("RFC3339 +06: got %v", got)
	}

	zulu := "2026-09-04T00:00:00Z"
	got = DateOnlyPtr(&zulu)
	if got == nil || *got != "2026-09-04" {
		t.Fatalf("RFC3339 Z: got %v", got)
	}

	plain := "2026-09-04"
	got = DateOnlyPtr(&plain)
	if got == nil || *got != "2026-09-04" {
		t.Fatalf("plain date: got %v", got)
	}

	if DateOnlyPtr(nil) != nil {
		t.Fatal("nil should stay nil")
	}
}

func TestTimeOnlyPtr(t *testing.T) {
	plain := "10:05:00"
	got := TimeOnlyPtr(&plain)
	if got == nil || *got != "10:05:00" {
		t.Fatalf("plain time: got %v", got)
	}

	short := "10:05"
	got = TimeOnlyPtr(&short)
	if got == nil || *got != "10:05:00" {
		t.Fatalf("HH:MM: got %v", got)
	}
}
