package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// M6: `--headless --file FILE --moves SOL` replays the first level of FILE
// through the real rules engine; the last line must be "solved"/"not solved".
// Ground truth (not this program's output):
//   - Wiki example ##### / #@$.# / ##### solves with `R` (ACCEPTANCE.md M2,
//     hand-derived; QA-verified `R` exit 0 on 2026-12-15).
//   - Pinned Boxoban puzzle 0 (wantPuzzle0, transcribed from the reference
//     000.txt) is solved by `UUUUdddrUUUURdrUlULLLdR` — 23 moves, 15 pushes,
//     confirmed against an independent Python trace of the GOAL.md rules
//     (NOTES.md QA 2026-12-15).

func writeM6File(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "level.xsb")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestM6HeadlessFileWikiSolved(t *testing.T) {
	p := writeM6File(t, "#####\n#@$.# \n#####\n")
	var sb strings.Builder
	if err := runHeadlessFile(p, "R", &sb); err != nil {
		t.Fatalf("runHeadlessFile: %v", err)
	}
	// Hand-traced from GOAL.md rules: R pushes the box onto the goal (col 3)
	// and the player takes its place (col 2), leaving col 1 empty floor.
	want := "#####\n# @*#\n#####\nsolved\n"
	if sb.String() != want {
		t.Errorf("output %q, want %q", sb.String(), want)
	}
}

func TestM6HeadlessFileBuiltinPuzzle0Solved(t *testing.T) {
	p := writeM6File(t, wantPuzzle0)
	var sb strings.Builder
	if err := runHeadlessFile(p, "UUUUdddrUUUURdrUlULLLdR", &sb); err != nil {
		t.Fatalf("runHeadlessFile: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("%d lines, want 11 (10 board + verdict): %q", len(lines), sb.String())
	}
	if lines[10] != "solved" {
		t.Errorf("verdict %q, want \"solved\"", lines[10])
	}
}

func TestM6HeadlessFileWrongMovesNotSolved(t *testing.T) {
	p := writeM6File(t, "#####\n#@$.# \n#####\n")
	var sb strings.Builder
	// `l` walks into the wall: a legal blocked no-op, board unchanged.
	if err := runHeadlessFile(p, "l", &sb); err != nil {
		t.Fatalf("runHeadlessFile: %v", err)
	}
	want := "#####\n#@$.#\n#####\nnot solved\n"
	if sb.String() != want {
		t.Errorf("output %q, want %q", sb.String(), want)
	}
}

func TestM6HeadlessFileBadFiles(t *testing.T) {
	var errOut bytes.Buffer
	errOut.Reset()
	if rc := run([]string{"--headless", "--file", "/nonexistent/x.xsb", "--moves", "R"}, &bytes.Buffer{}, &errOut); rc != 1 {
		t.Errorf("nonexistent: rc %d, want 1", rc)
	}
	if !strings.Contains(errOut.String(), "nonexistent") {
		t.Errorf("stderr %q must name the file", errOut.String())
	}
	empty := writeM6File(t, "\n\n")
	errOut.Reset()
	if rc := run([]string{"--headless", "--file", empty, "--moves", "R"}, &bytes.Buffer{}, &errOut); rc != 1 {
		t.Errorf("empty: rc %d, want 1", rc)
	}
	if !strings.Contains(errOut.String(), "empty file") {
		t.Errorf("stderr %q must report the empty file", errOut.String())
	}
}

func TestM6HeadlessFileFlagDispatch(t *testing.T) {
	// The CLI dispatch accepts --file (m6.sh contract); rc 0 with the wiki
	// solution, and the usage error when neither/both of --level/--file.
	p := writeM6File(t, "#####\n#@$.# \n#####\n")
	if rc := run([]string{"--headless", "--file", p, "--moves", "R"}, &bytes.Buffer{}, &bytes.Buffer{}); rc != 0 {
		t.Errorf("--file dispatch: rc %d, want 0", rc)
	}
	var errOut bytes.Buffer
	if rc := run([]string{"--headless", "--moves", "R"}, &bytes.Buffer{}, &errOut); rc != 1 {
		t.Errorf("neither --level nor --file: rc %d, want 1", rc)
	}
	if rc := run([]string{"--headless", "--level", "1", "--file", p, "--moves", "R"}, &bytes.Buffer{}, &errOut); rc != 1 {
		t.Errorf("both flags: rc %d, want 1", rc)
	}
}
