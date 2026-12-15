package main

import (
	"strings"
	"testing"
)

// TestRedrawBytesNoClear: redraws after entry never clear the whole screen —
// cursor home and overwrite in place (GOAL: "redrawn in place ... not
// scrolled"); the single full-screen clear lives in enterSeq, not here.
func TestRedrawBytesNoClear(t *testing.T) {
	b := string(redrawBytes([]string{"######", "@"}))
	if !strings.HasPrefix(b, "\x1b[H") {
		t.Errorf("redraw does not start at cursor home: %q", b)
	}
	if strings.Contains(b, "\x1b[2J") {
		t.Errorf("redraw clears the screen (%q), want in-place overwrite", b)
	}
}

// TestRedrawBytesErasesStaleTail: every line erases to end-of-line so a
// shorter line overwrites a longer stale one without residue, and the frame
// ends without a newline (a trailing newline on the bottom row could scroll).
func TestRedrawBytesErasesStaleTail(t *testing.T) {
	b := string(redrawBytes([]string{"0123456789", "ab"}))
	if !strings.Contains(b, "0123456789\x1b[K\r\n") {
		t.Errorf("long line lacks erase-to-EOL + CR/LF: %q", b)
	}
	if !strings.Contains(b, "ab\x1b[K") {
		t.Errorf("short line lacks erase-to-EOL: %q", b)
	}
	if strings.HasSuffix(b, "\r\n") {
		t.Errorf("redraw ends with a newline (can scroll): %q", b)
	}
}

// TestEnterSeqClearsOnce: entering the alternate screen clears exactly once
// (the one \e[2J a keyed session is allowed), and leaving it never clears.
func TestEnterSeqClearsOnce(t *testing.T) {
	if n := strings.Count(enterSeq, "\x1b[2J"); n != 1 {
		t.Errorf("enterSeq has %d \\e[2J, want 1: %q", n, enterSeq)
	}
	if !strings.Contains(enterSeq, "\x1b[?1049h") || !strings.Contains(enterSeq, "\x1b[?25l") {
		t.Errorf("enterSeq lost alt-screen/cursor-hide: %q", enterSeq)
	}
	if strings.Contains(exitSeq, "\x1b[2J") {
		t.Errorf("exitSeq clears the screen: %q", exitSeq)
	}
}
