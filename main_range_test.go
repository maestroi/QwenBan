package main

// TestLevelRangeOutside: GOAL — "A level number outside 1–100 … gives a
// one-line error and exit code 1, never a panic." Every such value,
// including 0 (the old "open the list" sentinel), must be rejected as a
// range error before the terminal is touched. The 1–100 class comes from
// GOAL.md, not from this program's output.
import (
	"strings"
	"testing"
)

func TestLevelRangeOutside(t *testing.T) {
	cases := [][]string{
		{"--level", "0"}, // was the list sentinel; GOAL says error
		{"--level", "-3"},
		{"--level", "101"},
		{"--level", "1000"},
		{"--level=0"},
		{"--level=-5"},
		{"--level=999999"},
	}
	for _, args := range cases {
		err := run(append([]string{}, args...))
		if err == nil {
			t.Errorf("qwenban %v: want range error, got nil (list opened?)", args)
			continue
		}
		if !strings.Contains(err.Error(), "out of range") {
			t.Errorf("qwenban %v: want \"out of range\" error, got %q", args, err)
		}
	}
}

// TestLevelRangeInside: 1 and 100 must not be rejected as out of range
// (the TUI may then fail without a terminal; that error is fine, a range
// error is not).
func TestLevelRangeInside(t *testing.T) {
	for _, args := range [][]string{{"--level", "1"}, {"--level", "100"}} {
		err := run(append([]string{}, args...))
		if err != nil && strings.Contains(err.Error(), "out of range") {
			t.Errorf("qwenban %v: valid level rejected: %q", args, err)
		}
	}
}
