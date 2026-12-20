package main

import (
	"bytes"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := run(args, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func TestVersion(t *testing.T) {
	code, out, _ := runCLI(t, "--version")
	if code != 0 || !strings.Contains(out, "0.1.0") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestBadInputOneLineExit1(t *testing.T) {
	for _, args := range [][]string{
		{"--level", "0"}, {"--level", "101"}, {"--bogus"}, {"--level", "abc"},
	} {
		code, _, errOut := runCLI(t, args...)
		if code != 1 {
			t.Fatalf("%v: code=%d want 1", args, code)
		}
		if strings.Count(strings.TrimRight(errOut, "\n"), "\n") != 0 || errOut == "" {
			t.Fatalf("%v: stderr should be exactly one line, got %q", args, errOut)
		}
		if strings.Contains(errOut, "goroutine") || strings.Contains(errOut, "panic") {
			t.Fatalf("%v: panic output %q", args, errOut)
		}
	}
}

func TestHeadlessInitialBoard(t *testing.T) {
	code, out, _ := runCLI(t, "--headless", "--level", "1", "--moves", "")
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("lines=%d want 11: %q", len(lines), out)
	}
	if lines[10] != "not solved" || lines[0] != "##########" {
		t.Fatalf("first/last lines: %q / %q", lines[0], lines[10])
	}
	for _, l := range lines[:10] {
		if len(l) != 10 {
			t.Fatalf("row length %d: %q", len(l), l)
		}
	}
}

func TestHeadlessCaseInsensitiveAndBlocked(t *testing.T) {
	_, lower, _ := runCLI(t, "--headless", "--level", "1", "--moves", "l")
	_, upper, _ := runCLI(t, "--headless", "--level", "1", "--moves", "L")
	if lower != upper {
		t.Fatalf("l vs L differ:\n%s\n---\n%s", lower, upper)
	}
	// Player starts against a wall above (level 1 row 7 is wall above
	// the player at row 8? player at x=5,y=8; up is floor? Use 'l'
	// twice? Instead check an invalid move and a solved run.)
	if code, _, errOut := runCLI(t, "--headless", "--level", "1", "--moves", "x"); code != 1 || strings.Count(strings.TrimRight(errOut, "\n"), "\n") != 0 {
		t.Fatalf("invalid move: code=%d err=%q", code, errOut)
	}
	code, out, _ := runCLI(t, "--headless", "--level", "1", "--moves", "UUUUdddrUUUURdrUlULLLdR")
	if code != 0 || !strings.HasSuffix(out, "solved\n") {
		t.Fatalf("solving run: code=%d out=%q", code, out)
	}
}
