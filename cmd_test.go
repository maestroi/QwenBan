package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTemp writes content to a file in a temp dir and returns its path.
func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSolveCommand(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	path := writeTemp(t, "t.xsb", "#####\n#@$.#\n#####\n")
	var out, errb bytes.Buffer
	code := run([]string{"solve", path}, os.Stdin, &out, &errb)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q; want 0", code, errb.String())
	}
	if got := strings.TrimRight(out.String(), "\n"); got != "R" && got != "r" {
		t.Errorf("solution = %q; want R (or r)", got)
	}
}

func TestSolveNoSolution(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	path := writeTemp(t, "dead.xsb", "#####\n#$@.#\n#####\n")
	var out, errb bytes.Buffer
	code := run([]string{"solve", path}, os.Stdin, &out, &errb)
	if code != 1 {
		t.Errorf("exit = %d; want 1", code)
	}
	if strings.TrimRight(out.String(), "\n") != "no solution" {
		t.Errorf("stdout = %q; want 'no solution'", out.String())
	}
}

func TestSolveErrors(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	cases := []struct {
		name  string
		args  []string
		match string
	}{
		{"no args", []string{"solve"}, "solve needs one level file"},
		{"two args", []string{"solve", "a", "b"}, "solve needs one level file"},
		{"missing", []string{"solve", filepath.Join(t.TempDir(), "no.xsb")}, "no such file"},
	}
	for _, c := range cases {
		var out, errb bytes.Buffer
		code := run(c.args, os.Stdin, &out, &errb)
		if code != 1 || !strings.Contains(errb.String(), c.match) {
			t.Errorf("%s: exit = %d, stderr = %q; want 1 and %q", c.name, code, errb.String(), c.match)
		}
		if n := strings.Count(strings.TrimRight(errb.String(), "\n"), "\n") + 1; n != 1 {
			t.Errorf("%s: stderr is not one line: %q", c.name, errb.String())
		}
	}
}

func TestPlayFileErrors(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	empty := writeTemp(t, "empty.xsb", "; just a comment\n\n")
	open := writeTemp(t, "open.xsb", "#####\n#@$.#\n")
	mismatch := writeTemp(t, "mismatch.xsb", "######\n#@$. .#\n######\n")
	cases := []struct {
		name  string
		path  string
		match string
	}{
		{"no file", "", "play needs one level file"},
		{"no levels", empty, "no levels in file"},
		{"not closed", open, "level 1 is not closed by walls"},
		{"counts differ", mismatch, "level 1 has 1 boxes and 2 goals"},
	}
	for _, c := range cases {
		args := []string{"play"}
		if c.path != "" {
			args = append(args, c.path)
		}
		var out, errb bytes.Buffer
		code := run(args, os.Stdin, &out, &errb)
		if code != 1 || !strings.Contains(errb.String(), c.match) {
			t.Errorf("%s: exit = %d, stderr = %q; want 1 and %q", c.name, code, errb.String(), c.match)
		}
		if strings.Contains(errb.String(), "panic") {
			t.Errorf("%s: panicked: %q", c.name, errb.String())
		}
	}
}

func TestHeadlessFile(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	path := writeTemp(t, "t.xsb", "#####\n#@$.#\n#####\n")
	var out, errb bytes.Buffer
	code := run([]string{"--headless", "--file", path, "--level", "1", "--moves", "R"}, os.Stdin, &out, &errb)
	if code != 0 || errb.String() != "" {
		t.Fatalf("exit = %d, stderr = %q; want 0, empty", code, errb.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 4 || lines[3] != "solved" {
		t.Errorf("out = %q; want 4 lines ending solved", out.String())
	}
	// Out of range level: one line, exit 1.
	out.Reset()
	errb.Reset()
	code = run([]string{"--headless", "--file", path, "--level", "2", "--moves", ""}, os.Stdin, &out, &errb)
	if code != 1 || strings.Count(strings.TrimRight(errb.String(), "\n"), "\n")+1 != 1 {
		t.Errorf("level 2 of a one-level file: exit = %d, stderr = %q", code, errb.String())
	}
}

func TestFileNeedsHeadless(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out, errb bytes.Buffer
	code := run([]string{"--file", "whatever.xsb", "--level", "1"}, os.Stdin, &out, &errb)
	if code != 1 {
		t.Errorf("exit = %d; want 1", code)
	}
}
