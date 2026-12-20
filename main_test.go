package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const level1Solution = "uuuudddruuuurdrulullldr"

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
		check   func(t *testing.T, o options)
	}{
		{args: nil, check: func(t *testing.T, o options) {
			if o.headless || o.version || o.hasLevel || o.hasMoves {
				t.Errorf("empty args gave %+v", o)
			}
		}},
		{args: []string{"--headless", "--level", "7", "--moves", "lurd"}, check: func(t *testing.T, o options) {
			if !o.headless || o.level != 7 || o.moves != "lurd" {
				t.Errorf("got %+v", o)
			}
		}},
		{args: []string{"--headless", "--level=100", "--moves="}, check: func(t *testing.T, o options) {
			if !o.headless || o.level != 100 || !o.hasMoves || o.moves != "" {
				t.Errorf("got %+v", o)
			}
		}},
		{args: []string{"--version"}, check: func(t *testing.T, o options) {
			if !o.version {
				t.Errorf("got %+v", o)
			}
		}},
		{args: []string{"--level", "0"}, wantErr: "out of range"},
		{args: []string{"--level", "101"}, wantErr: "out of range"},
		{args: []string{"--level=-3"}, wantErr: "out of range"},
		{args: []string{"--level", "abc"}, wantErr: "invalid level"},
		{args: []string{"--level="}, wantErr: "invalid level"},
		{args: []string{"--level"}, wantErr: "needs a value"},
		{args: []string{"--moves"}, wantErr: "needs a value"},
		{args: []string{"--bogus"}, wantErr: "unknown flag"},
		{args: []string{"-x"}, wantErr: "unknown flag"},
		{args: []string{"extra"}, wantErr: "unexpected argument"},
	}
	for _, tc := range tests {
		o, err := parseArgs(tc.args)
		if tc.wantErr != "" {
			if err == nil {
				t.Errorf("parseArgs(%q) succeeded, want error containing %q", tc.args, tc.wantErr)
				continue
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("parseArgs(%q) error = %q, want it to contain %q", tc.args, err, tc.wantErr)
			}
			if strings.Contains(err.Error(), "\n") {
				t.Errorf("parseArgs(%q) error is not one line: %q", tc.args, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseArgs(%q): %v", tc.args, err)
			continue
		}
		tc.check(t, o)
	}
}

func TestHeadlessOutput(t *testing.T) {
	var out bytes.Buffer
	if err := headless(1, "", &out); err != nil {
		t.Fatalf("headless: %v", err)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("got %d lines, want 11:\n%s", len(lines), out.String())
	}
	for i := 0; i < 10; i++ {
		if len(lines[i]) != 10 {
			t.Errorf("board row %d = %q, want 10 chars", i, lines[i])
		}
	}
	if lines[0] != "##########" || lines[8] != "#####@####" {
		t.Errorf("unexpected board:\n%s", out.String())
	}
	if lines[10] != "not solved" {
		t.Errorf("last line = %q, want not solved", lines[10])
	}
}

func TestHeadlessSolved(t *testing.T) {
	for _, moves := range []string{level1Solution, strings.ToUpper(level1Solution)} {
		var out bytes.Buffer
		if err := headless(1, moves, &out); err != nil {
			t.Fatalf("headless(%q): %v", moves, err)
		}
		lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
		if len(lines) != 11 {
			t.Fatalf("got %d lines, want 11", len(lines))
		}
		if lines[10] != "solved" {
			t.Errorf("moves %q: last line = %q, want solved", moves, lines[10])
		}
		foundStar := false
		for _, row := range lines[:10] {
			if strings.Contains(row, "*") {
				foundStar = true
			}
		}
		if !foundStar {
			t.Errorf("moves %q: no '*' on the solved board:\n%s", moves, out.String())
		}
		want := "##########\n###    * #\n## *    *#\n##   @*  #\n#####    #\n####   ###\n#####  ###\n#####  ###\n##### ####\n##########\nsolved\n"
		if out.String() != want {
			t.Errorf("moves %q: board mismatch:\n got:\n%s\nwant:\n%s", moves, out.String(), want)
		}
	}
}

func TestHeadlessBlockedAndInvalid(t *testing.T) {
	// Walking into the top wall does nothing and counts no move.
	var out bytes.Buffer
	if err := headless(1, strings.Repeat("u", 20), &out); err != nil {
		t.Fatalf("headless blocked: %v", err)
	}
	if !strings.HasSuffix(out.String(), "\nnot solved\n") {
		t.Errorf("blocked moves changed outcome:\n%s", out.String())
	}
	// An invalid move letter is a one-line error.
	for _, bad := range []string{"x", "Ux", "lurd?", " ", "udlr1"} {
		err := headless(1, bad, &out)
		if err == nil {
			t.Errorf("headless(%q) succeeded, want error", bad)
			continue
		}
		if strings.Contains(err.Error(), "\n") {
			t.Errorf("headless(%q) error is not one line: %q", bad, err)
		}
	}
}

func TestHeadlessLevelRange(t *testing.T) {
	if err := headless(0, "", &bytes.Buffer{}); err == nil {
		t.Error("headless(0) succeeded, want error")
	}
	if err := headless(101, "", &bytes.Buffer{}); err == nil {
		t.Error("headless(101) succeeded, want error")
	}
	var out bytes.Buffer
	if err := headless(100, "", &out); err != nil {
		t.Fatalf("headless(100): %v", err)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 11 || lines[10] != "not solved" {
		t.Errorf("headless(100) output wrong:\n%s", out.String())
	}
}

func TestRunExitCodes(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"headless not solved", []string{"--headless", "--level", "1", "--moves", ""}, 0, "not solved\n", ""},
		{"headless solved", []string{"--headless", "--level=1", "--moves=" + level1Solution}, 0, "solved\n", ""},
		{"headless bad move", []string{"--headless", "--level", "1", "--moves", "x"}, 1, "", "invalid move"},
		{"headless bad level", []string{"--headless", "--level", "101", "--moves", ""}, 1, "", "out of range"},
		{"version", []string{"--version"}, 0, "0.1.0", ""},
		{"level out of range", []string{"--level", "0"}, 1, "", "out of range"},
		{"unknown flag", []string{"--nope"}, 1, "", "unknown flag"},
		{"moves without headless", []string{"--moves", "u"}, 1, "", "--headless"},
	}
	for i, tc := range cases {
		outPath := filepath.Join(dir, "out"+string(rune('0'+i)))
		f, err := os.Create(outPath)
		if err != nil {
			t.Fatal(err)
		}
		var errBuf bytes.Buffer
		code := run(tc.args, os.Stdin, f, &errBuf)
		f.Close()
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		if code != tc.wantCode {
			t.Errorf("%s: code = %d, want %d (stderr %q)", tc.name, code, tc.wantCode, errBuf.String())
		}
		if tc.wantOut != "" && !strings.Contains(string(data), tc.wantOut) {
			t.Errorf("%s: stdout = %q, want it to contain %q", tc.name, string(data), tc.wantOut)
		}
		if tc.wantErr != "" {
			if !strings.Contains(errBuf.String(), tc.wantErr) {
				t.Errorf("%s: stderr = %q, want it to contain %q", tc.name, errBuf.String(), tc.wantErr)
			}
			if strings.Count(strings.TrimRight(errBuf.String(), "\n"), "\n") != 0 {
				t.Errorf("%s: stderr is not one line: %q", tc.name, errBuf.String())
			}
		}
		if tc.wantErr == "" && errBuf.Len() != 0 {
			t.Errorf("%s: unexpected stderr %q", tc.name, errBuf.String())
		}
	}
}
