package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// misFile is the file from the plan's check: level 1 is valid, level 2 has
// 1 box and 2 goals, so the whole file is invalid.
func misFile(t *testing.T) string {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	return writeTemp(t, "mis.xsb", "#####\n#@$.#\n#####\n\n#####\n#@$..#\n#####\n")
}

// TestSolveRejectsInvalidLaterLevel: solve must report a file whose later
// level is invalid with the one-line error naming file and level, exit 1 —
// not silently solve level 1.
func TestSolveRejectsInvalidLaterLevel(t *testing.T) {
	path := misFile(t)
	var out, errb bytes.Buffer
	code := run([]string{"solve", path}, os.Stdin, &out, &errb)
	if code != 1 {
		t.Errorf("solve: exit = %d; want 1 (stdout = %q)", code, out.String())
	}
	if out.String() != "" {
		t.Errorf("solve: printed %q; want nothing on stdout", out.String())
	}
	if !strings.Contains(errb.String(), path) || !strings.Contains(errb.String(), "level 2 has 1 boxes and 2 goals") {
		t.Errorf("solve: stderr = %q; want one line naming the file and 'level 2 has 1 boxes and 2 goals'", errb.String())
	}
	if n := strings.Count(strings.TrimRight(errb.String(), "\n"), "\n") + 1; n != 1 {
		t.Errorf("solve: stderr is not one line: %q", errb.String())
	}
}

// TestHeadlessFileRejectsInvalidLaterLevel: --headless --file plays level 1
// of the same invalid file; it must give the same one-line error, exit 1.
func TestHeadlessFileRejectsInvalidLaterLevel(t *testing.T) {
	path := misFile(t)
	var out, errb bytes.Buffer
	code := run([]string{"--headless", "--file", path, "--level", "1"}, os.Stdin, &out, &errb)
	if code != 1 {
		t.Errorf("headless: exit = %d; want 1 (stdout = %q)", code, out.String())
	}
	if out.String() != "" {
		t.Errorf("headless: printed %q; want nothing on stdout", out.String())
	}
	if !strings.Contains(errb.String(), path) || !strings.Contains(errb.String(), "level 2 has 1 boxes and 2 goals") {
		t.Errorf("headless: stderr = %q; want one line naming the file and 'level 2 has 1 boxes and 2 goals'", errb.String())
	}
}

// TestValidTwoLevelFileStillSolves: the fix must not break a valid
// multi-level file (regression guard).
func TestValidTwoLevelFileStillSolves(t *testing.T) {
	path := misFile(t) // reuse: overwrite with two valid levels
	os.WriteFile(path, []byte("#####\n#@$.#\n#####\n\n#####\n#@$.#\n#####\n"), 0o644)
	var out, errb bytes.Buffer
	if code := run([]string{"solve", path}, os.Stdin, &out, &errb); code != 0 {
		t.Fatalf("solve: exit = %d, stderr = %q; want 0", code, errb.String())
	}
	if got := strings.TrimRight(out.String(), "\n"); got != "R" && got != "r" {
		t.Errorf("solve: solution = %q; want R (or r)", got)
	}
}
