package main

import (
	"bytes"
	"strings"
	"testing"

	"qwenban/game"
	"qwenban/levels"
)

func TestVersionFlag(t *testing.T) {
	if code := run([]string{"--version"}); code != 0 {
		t.Fatalf("--version exit = %d, want 0", code)
	}
}

func TestErrorPaths(t *testing.T) {
	for _, args := range [][]string{
		{"--level", "101"},
		{"--level", "0"},
		{"--level", "abc"},
		{"--bogus"},
		{"--moves", "u"},
		{"--headless"},
	} {
		if code := run(args); code != 1 {
			t.Errorf("run(%v) exit = %d, want 1", args, code)
		}
	}
}

func TestHeadlessSolved(t *testing.T) {
	var buf bytes.Buffer
	code := headless(&buf, 1, "urUUUUdrrululllrddrdddlUUUUlurrr")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("output has %d lines, want 11 (board + verdict)", len(lines))
	}
	if lines[10] != "solved" {
		t.Fatalf("last line = %q, want solved", lines[10])
	}
}

func TestHeadlessBadLetter(t *testing.T) {
	var buf bytes.Buffer
	if code := headless(&buf, 1, "urX"); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
}

func TestHeadlessBlockedMove(t *testing.T) {
	var buf bytes.Buffer
	if code := headless(&buf, 1, "d"); code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	// blocked: board unchanged, not solved
	rows, _ := levels.Rows(1)
	for i := range rows {
		if lines[i] != rows[i] {
			t.Fatalf("row %d changed by a blocked move:\n%s\nwant %s", i, lines[i], rows[i])
		}
	}
	if lines[10] != "not solved" {
		t.Fatalf("last line = %q", lines[10])
	}
}

func TestAllLevelsPlayable(t *testing.T) {
	for n := 1; n <= levels.Count; n++ {
		rows, err := levels.Rows(n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := game.New(rows); err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
	}
}
