package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout runs fn with os.Stdout redirected to a pipe and returns
// what it printed plus fn's error.
func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	done := make(chan string)
	go func() {
		var b strings.Builder
		io.Copy(&b, r)
		done <- b.String()
	}()
	fnErr := fn()
	w.Close()
	os.Stdout = orig
	out := <-done
	return out, fnErr
}

func TestParseFlags(t *testing.T) {
	o, err := parseFlags([]string{"--version"})
	if err != nil || !o.version {
		t.Fatalf("version: %v %v", o, err)
	}
	o, err = parseFlags([]string{"--level", "5"})
	if err != nil || o.level != 5 {
		t.Fatalf("level: %v %v", o, err)
	}
	o, err = parseFlags([]string{"--level=42"})
	if err != nil || o.level != 42 {
		t.Fatalf("level=: %v %v", o, err)
	}
	o, err = parseFlags([]string{"--headless", "--level", "1", "--moves", "luLU"})
	if err != nil || !o.headless || o.level != 1 || o.moves != "luLU" {
		t.Fatalf("headless: %v %v", o, err)
	}
	for _, bad := range [][]string{
		{"--bogus"},
		{"--level"},
		{"--level", "x"},
		{"--level", "0"},
		{"--moves", "l"},
		{"--headless"},
		{"--headless", "--level", "1"},
	} {
		if _, err := parseFlags(bad); err == nil {
			t.Fatalf("%v should fail", bad)
		}
	}
}

func TestMoveDir(t *testing.T) {
	for _, c := range "lurdlurdlurdlurdlurdlurdlurdlurdlurd" {
		if _, ok := moveDir(c); !ok {
			t.Fatalf("letter %q should be a move", c)
		}
	}
	for _, c := range "xyzX1 #" {
		if _, ok := moveDir(c); ok {
			t.Fatalf("letter %q should not be a move", c)
		}
	}
}

// TestHeadlessLevelOnePush runs the headless path on level 1: one push
// of the box up, board changed, not solved.
func TestHeadlessLevelOnePush(t *testing.T) {
	// Capture by re-running: runHeadless prints, so test through a pipe.
	out, err := captureStdout(t, func() error {
		return runHeadless(options{level: 1, headless: true, moves: "u", movesSet: true})
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("got %d lines:\n%s", len(lines), out)
	}
	if lines[10] != "not solved" {
		t.Fatalf("last line %q", lines[10])
	}
	// Puzzle 0: the box at (7,5) is pushed up to (6,5), next to the box
	// already at (6,6); the player takes its place at (7,5).
	if lines[7] != "#####@ ###" {
		t.Fatalf("row 8 after push: %q", lines[7])
	}
	if lines[6] != "#####$$###" {
		t.Fatalf("row 7 after push: %q", lines[6])
	}
}

func TestHeadlessInvalidMove(t *testing.T) {
	_, err := captureStdout(t, func() error {
		return runHeadless(options{level: 1, headless: true, moves: "xu", movesSet: true})
	})
	if err == nil || !strings.Contains(err.Error(), "invalid move") {
		t.Fatalf("invalid move should error, got %v", err)
	}
}

func TestHeadlessBlockedMoveDoesNothing(t *testing.T) {
	// Level 1 starts with the player fully boxed in except for the box
	// above: pushing it up works, moving right/left/down is a wall.
	out, err := captureStdout(t, func() error {
		return runHeadless(options{level: 1, headless: true, moves: "ldru", movesSet: true})
	})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if lines[10] != "not solved" {
		t.Fatalf("last line %q", lines[10])
	}
	// Only the final "u" moved: same board as the single-push run above.
	out2, err := captureStdout(t, func() error {
		return runHeadless(options{level: 1, headless: true, moves: "u", movesSet: true})
	})
	if err != nil {
		t.Fatal(err)
	}
	if out != out2 {
		t.Fatalf("blocked moves changed the board:\n%s\nvs\n%s", out, out2)
	}
}
