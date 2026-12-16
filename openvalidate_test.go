package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestSolveAndHeadlessValidateOpenLevel: a level not closed by walls must
// give the one-line error naming file and level (exit 1) from `solve` and
// `--headless --file` too, never a solution or a played board.
func TestSolveAndHeadlessValidateOpenLevel(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	open := writeTemp(t, "open.xsb", "#####\n#@$.\n#####\n")
	cases := []struct {
		name string
		args []string
	}{
		{"solve open", []string{"solve", open}},
		{"headless file open", []string{"--headless", "--file", open, "--level", "1"}},
	}
	for _, c := range cases {
		var out, errb bytes.Buffer
		code := run(c.args, os.Stdin, &out, &errb)
		if code != 1 {
			t.Errorf("%s: exit = %d; want 1 (stderr = %q, stdout = %q)", c.name, code, errb.String(), out.String())
		}
		if out.String() != "" {
			t.Errorf("%s: printed %q; want nothing on stdout", c.name, out.String())
		}
		if !strings.Contains(errb.String(), "level 1 is not closed by walls") || !strings.Contains(errb.String(), open) {
			t.Errorf("%s: stderr = %q; want one line naming the file and 'level 1 is not closed by walls'", c.name, errb.String())
		}
		if n := strings.Count(strings.TrimRight(errb.String(), "\n"), "\n") + 1; n != 1 {
			t.Errorf("%s: stderr is not one line: %q", c.name, errb.String())
		}
	}
}

// TestSolveAndHeadlessStillWorkOnValidFile: the fix must not break the
// valid path (regression guard).
func TestSolveAndHeadlessStillWorkOnValidFile(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	path := writeTemp(t, "t.xsb", "#####\n#@$.#\n#####\n")
	var out, errb bytes.Buffer
	if code := run([]string{"solve", path}, os.Stdin, &out, &errb); code != 0 {
		t.Fatalf("solve: exit = %d, stderr = %q; want 0", code, errb.String())
	}
	if got := strings.TrimRight(out.String(), "\n"); got != "R" && got != "r" {
		t.Errorf("solve: solution = %q; want R (or r)", got)
	}
	out.Reset()
	errb.Reset()
	code := run([]string{"--headless", "--file", path, "--level", "1", "--moves", "R"}, os.Stdin, &out, &errb)
	if code != 0 || !strings.HasSuffix(strings.TrimRight(out.String(), "\n"), "\nsolved") {
		t.Errorf("headless: exit = %d, out = %q; want 0 and solved", code, out.String())
	}
}
