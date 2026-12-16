package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// runOut runs the program with args and returns exit code, stdout, stderr.
func runOut(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, os.Stdin, &out, &errb)
	return code, out.String(), errb.String()
}

var puzzle0 = []string{
	"##########",
	"###    . #",
	"## .   $.#",
	"##    .$ #",
	"#####    #",
	"####   ###",
	"##### $###",
	"#####$ ###",
	"#####@####",
	"##########",
}

// solution000 solves puzzle 0 (verified with an independent BFS solver and
// with Python against the Sokoban rules).
const solution000 = "UUUUdddrUUUURdrUlULLLdR"

func TestVersion(t *testing.T) {
	code, out, _ := runOut(t, "--version")
	if code != 0 {
		t.Fatalf("exit = %d; want 0", code)
	}
	if out != version+"\n" {
		t.Errorf("stdout = %q; want %q", out, version+"\n")
	}
}

func TestHeadlessEmptyMovesPrintsLevelVerbatim(t *testing.T) {
	code, out, _ := runOut(t, "--headless", "--level", "1", "--moves", "")
	if code != 0 {
		t.Fatalf("exit = %d; want 0", code)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("got %d lines; want 11 (10 rows + outcome)", len(lines))
	}
	for i := range puzzle0 {
		if lines[i] != puzzle0[i] {
			t.Errorf("row %d = %q, want %q", i, lines[i], puzzle0[i])
		}
	}
	if lines[10] != "not solved" {
		t.Errorf("last line = %q; want %q", lines[10], "not solved")
	}
}

func TestHeadlessKnownSolutionSolves(t *testing.T) {
	code, out, errb := runOut(t, "--headless", "--level", "1", "--moves", solution000)
	if code != 0 || errb != "" {
		t.Fatalf("exit = %d, stderr = %q; want 0, empty", code, errb)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if lines[len(lines)-1] != "solved" {
		t.Errorf("last line = %q; want %q", lines[len(lines)-1], "solved")
	}
	// All four goals hold a box: render must show no '$' and no '.' left.
	for _, l := range lines[:10] {
		if strings.ContainsAny(l, "$.") {
			t.Errorf("row %q still has a loose box or goal", l)
		}
	}
}

func TestHeadlessLowercaseSolutionAlsoSolves(t *testing.T) {
	lower := strings.ToLower(solution000)
	code, out, _ := runOut(t, "--headless", "--level", "1", "--moves", lower)
	if code != 0 {
		t.Fatalf("exit = %d; want 0", code)
	}
	if lines := strings.Split(strings.TrimRight(out, "\n"), "\n"); lines[len(lines)-1] != "solved" {
		t.Errorf("last line = %q; want %q", lines[len(lines)-1], "solved")
	}
}

func TestHeadlessBlockedMoveDoesNothing(t *testing.T) {
	// Level 1: the player at (8,5) faces a wall to the left.
	code, out, _ := runOut(t, "--headless", "--level", "1", "--moves", "l")
	if code != 0 {
		t.Fatalf("exit = %d; want 0", code)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	for i := range puzzle0 {
		if lines[i] != puzzle0[i] {
			t.Errorf("row %d = %q, want %q (blocked move changed the board)", i, lines[i], puzzle0[i])
		}
	}
	if lines[10] != "not solved" {
		t.Errorf("last line = %q; want %q", lines[10], "not solved")
	}
}

func TestHeadlessBadMoveLetter(t *testing.T) {
	code, out, errb := runOut(t, "--headless", "--level", "1", "--moves", "lx")
	if code != 1 {
		t.Fatalf("exit = %d; want 1", code)
	}
	if out != "" {
		t.Errorf("stdout = %q; want empty", out)
	}
	if n := strings.Count(strings.TrimRight(errb, "\n"), "\n") + 1; n != 1 {
		t.Errorf("stderr = %q; want one line", errb)
	}
}

func TestBadLevelNumbers(t *testing.T) {
	for _, arg := range []string{"0", "101", "abc", "-5"} {
		code, out, errb := runOut(t, "--headless", "--level", arg, "--moves", "")
		if code != 1 || out != "" {
			t.Errorf("--level %s: exit = %d, stdout = %q; want 1, empty", arg, code, out)
		}
		if n := strings.Count(strings.TrimRight(errb, "\n"), "\n") + 1; n != 1 {
			t.Errorf("--level %s: stderr = %q; want one line", arg, errb)
		}
	}
}

func TestUnknownFlag(t *testing.T) {
	code, out, errb := runOut(t, "--bogus")
	if code != 1 || out != "" {
		t.Fatalf("exit = %d, stdout = %q; want 1, empty", code, out)
	}
	if n := strings.Count(strings.TrimRight(errb, "\n"), "\n") + 1; n != 1 {
		t.Errorf("stderr = %q; want one line", errb)
	}
}

func TestHeadlessWithoutLevel(t *testing.T) {
	code, out, errb := runOut(t, "--headless")
	if code != 1 || out != "" {
		t.Fatalf("exit = %d, stdout = %q; want 1, empty", code, out)
	}
	if n := strings.Count(strings.TrimRight(errb, "\n"), "\n") + 1; n != 1 {
		t.Errorf("stderr = %q; want one line", errb)
	}
}
