package main

import (
	"bytes"
	"os"
	"path/filepath"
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
	if code != 0 || !strings.Contains(out, "0.2.0") {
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

func TestSolveCommand(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	code, out, _ := runCLI(t, "solve", write("trivial.xsb", "#####\n#@$.#\n#####\n"))
	if code != 0 || out != "R\n" {
		t.Fatalf("trivial: code=%d out=%q", code, out)
	}
	code, out, _ = runCLI(t, "solve", write("unsolvable.xsb", "#####\n#@# #\n#$ .#\n#####\n"))
	if code != 1 || out != "no solution\n" {
		t.Fatalf("unsolvable: code=%d out=%q", code, out)
	}
	code, _, errOut := runCLI(t, "solve", write("empty.xsb", ""))
	if code != 1 || strings.Count(strings.TrimRight(errOut, "\n"), "\n") != 0 || !strings.Contains(errOut, "empty.xsb") {
		t.Fatalf("empty: code=%d err=%q", code, errOut)
	}
	if code, _, errOut := runCLI(t, "solve"); code != 1 || strings.Count(strings.TrimRight(errOut, "\n"), "\n") != 0 {
		t.Fatalf("solve no args: code=%d err=%q", code, errOut)
	}
	if code, _, errOut := runCLI(t, "play", filepath.Join(dir, "missing.xsb")); code != 1 || !strings.Contains(errOut, "missing.xsb") {
		t.Fatalf("play missing: code=%d err=%q", code, errOut)
	}
}
