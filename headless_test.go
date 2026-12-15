package main

import (
	"strings"
	"testing"
)

func TestHeadlessUpPush(t *testing.T) {
	var sb strings.Builder
	if err := runHeadless(1, "u", &sb); err != nil {
		t.Fatalf("runHeadless(1, \"u\"): %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("headless u: %d lines, want 11 (10 board + verdict)", len(lines))
	}
	// Expected board after the up-push, from the pinned puzzle 0 rows.
	wantBoard := []string{
		"##########",
		"###    . #",
		"## .   $.#",
		"##    .$ #",
		"#####    #",
		"####   ###",
		"#####$$###",
		"#####@ ###",
		"##### ####",
		"##########",
	}
	equalRows(t, lines[:10], wantBoard, "headless u board")
	if lines[10] != "not solved" {
		t.Errorf("headless u verdict: %q, want \"not solved\"", lines[10])
	}
}

func TestHeadlessBlockedMovePrintsPuzzleUnchanged(t *testing.T) {
	var sb strings.Builder
	if err := runHeadless(1, "d", &sb); err != nil {
		t.Fatalf("runHeadless(1, \"d\"): %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("headless d: %d lines, want 11", len(lines))
	}
	equalRows(t, lines[:10], rowsOf(t, wantPuzzle0), "headless d board (puzzle 0 unchanged)")
	if lines[10] != "not solved" {
		t.Errorf("headless d verdict: %q, want \"not solved\"", lines[10])
	}
}

func TestHeadlessUppercaseMoves(t *testing.T) {
	var sb strings.Builder
	if err := runHeadless(1, "U", &sb); err != nil {
		t.Fatalf("runHeadless(1, \"U\"): %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("headless U: %d lines, want 11", len(lines))
	}
	// Same board as lowercase u: caps parse the same.
	if lines[6] != "#####$$###" || lines[7] != "#####@ ###" {
		t.Errorf("headless U board differs from u: %q / %q", lines[6], lines[7])
	}
}

func TestHeadlessBadMoveErrors(t *testing.T) {
	var sb strings.Builder
	if err := runHeadless(1, "x", &sb); err == nil {
		t.Error("runHeadless(1, \"x\"): want error, got nil")
	}
	if err := runHeadless(0, "u", &sb); err == nil {
		t.Error("runHeadless(0, \"u\"): want error, got nil")
	}
}
