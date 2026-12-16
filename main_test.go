package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// runQwenban runs the program the way a person's shell does and returns
// stdout, stderr, exit code.
func runQwenban(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return out.String(), errOut.String(), code
}

func TestVersion(t *testing.T) {
	out, _, code := runQwenban(t, "--version")
	if code != 0 || out != "0.1.0\n" {
		t.Errorf("--version: code=%d out=%q; want 0, \"0.1.0\\n\"", code, out)
	}
}

func TestBadInputsOneLineExit1(t *testing.T) {
	cases := [][]string{
		{"--level", "0"},
		{"--level", "101"},
		{"--level", "abc"},
		{"--level"},
		{"--bogus"},
		{"-x"},
		{"--headless", "--level", "1", "--moves", "X"},
		{"--headless", "--level", "1", "--moves", "lq"},
		{"--headless"},
		{"--headless", "--level", "0", "--moves", "l"},
	}
	for _, args := range cases {
		out, errOut, code := runQwenban(t, args...)
		if code != 1 {
			t.Errorf("%v: code=%d; want 1", args, code)
		}
		lines := strings.Count(out+errOut, "\n")
		if lines != 1 {
			t.Errorf("%v: expected exactly one error line, got %d: %q%q", args, lines, out, errOut)
		}
	}
}

func TestHeadlessSolves(t *testing.T) {
	data, err := os.ReadFile("testdata/solutions.txt")
	if err != nil {
		t.Fatalf("read solutions: %v", err)
	}
	solutions := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(solutions) != 100 {
		t.Fatalf("solutions.txt has %d lines; want 100", len(solutions))
	}
	for i, sol := range solutions {
		level := i + 1
		out, _, code := runQwenban(t, "--headless", "--level", fmt.Sprint(level), "--moves", sol)
		if code != 0 {
			t.Errorf("level %d: code=%d; want 0", level, code)
			continue
		}
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if len(lines) != 11 {
			t.Errorf("level %d: expected 10 board rows + result, got %d", level, len(lines))
			continue
		}
		if lines[10] != "solved" {
			t.Errorf("level %d: last line %q; want solved", level, lines[10])
		}
		// The board must use only standard Sokoban characters.
		for r, row := range lines[:10] {
			if len(row) != 10 {
				t.Errorf("level %d row %d: %q", level, r, row)
				continue
			}
			for _, c := range row {
				if strings.IndexRune("#@+*$ .", c) < 0 {
					t.Errorf("level %d row %d: invalid character %q", level, r, c)
				}
			}
		}
	}
}

func TestHeadlessBlockedMoveChangesNothing(t *testing.T) {
	// Level 1 opens with the player against a wall on the left.
	before, _, code := runQwenban(t, "--headless", "--level", "1", "--moves", "l")
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	rows, err := Level(1)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join(rows, "\n") + "\nnot solved\n"
	if before != want {
		t.Errorf("blocked move changed the board:\n got %q\nwant %q", before, want)
	}
}

func TestHeadlessNotSolved(t *testing.T) {
	out, _, code := runQwenban(t, "--headless", "--level", "2", "--moves", "u")
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if lines[len(lines)-1] != "not solved" {
		t.Errorf("last line %q; want not solved", lines[len(lines)-1])
	}
}

func TestHeadlessUppercaseIsPush(t *testing.T) {
	// A solution in upper case must behave like the same letters lower
	// case: the game works out pushes itself.
	data, err := os.ReadFile("testdata/solutions.txt")
	if err != nil {
		t.Fatal(err)
	}
	sol := strings.Split(strings.TrimSpace(string(data)), "\n")[0]
	lower := strings.ToLower(sol)
	upper := strings.ToUpper(sol)
	outL, _, _ := runQwenban(t, "--headless", "--level", "1", "--moves", lower)
	outU, _, _ := runQwenban(t, "--headless", "--level", "1", "--moves", upper)
	if outL != outU {
		t.Errorf("case changes the outcome:\n%s\n%s", outL, outU)
	}
	if !strings.HasSuffix(outL, "solved\n") {
		t.Errorf("level 1 solution did not solve: %q", outL)
	}
}
