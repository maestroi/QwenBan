package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestVersionMatchesVersionFile compares --version output against the VERSION
// file (the single version source, external to the code).
func TestVersionMatchesVersionFile(t *testing.T) {
	raw, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	want := "qwenban " + strings.TrimSpace(string(raw))
	var out, errOut bytes.Buffer
	if rc := run([]string{"--version"}, &out, &errOut); rc != 0 {
		t.Fatalf("--version exit %d, want 0 (stderr: %s)", rc, errOut.String())
	}
	if got := strings.TrimSpace(out.String()); got != want {
		t.Errorf("--version printed %q, want %q", got, want)
	}
}

func TestLevelErrors(t *testing.T) {
	for _, bad := range []string{"0", "101", "-1", "abc", ""} {
		var out, errOut bytes.Buffer
		rc := run([]string{"--level", bad}, &out, &errOut)
		if rc != 1 {
			t.Errorf("--level %q exit %d, want 1", bad, rc)
			continue
		}
		combined := out.String() + errOut.String()
		if n := nonEmptyLines(combined); n != 1 {
			t.Errorf("--level %q printed %d non-empty lines, want 1: %q", bad, n, combined)
		}
		if strings.Contains(combined, "panic") || strings.Contains(combined, "goroutine") {
			t.Errorf("--level %q panicked: %q", bad, combined)
		}
	}
}

func TestUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	rc := run([]string{"--bogus"}, &out, &errOut)
	if rc != 1 {
		t.Fatalf("--bogus exit %d, want 1", rc)
	}
	combined := out.String() + errOut.String()
	if n := nonEmptyLines(combined); n != 1 {
		t.Errorf("--bogus printed %d non-empty lines, want 1: %q", n, combined)
	}
}

func nonEmptyLines(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}
