package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qwenban/internal/progress"
	"qwenban/internal/xsb"
)

// The hint key: from the current position the status line names the push
// (`hint: push the box at row R, column C <dir>`), the board marks the box
// to push next, a wrong push still leads to a hint when the position is
// solvable, and an unsolvable position says so.
func TestHintFlow(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	u := &ui{sel: 1}
	u.startLevel(1)

	u.handleKey([]byte{'h'})
	if !strings.HasPrefix(u.hintMsg, "hint: push the box at row ") {
		t.Fatalf("hintMsg = %q", u.hintMsg)
	}
	if u.hint == nil {
		t.Fatal("no box marked for the hint")
	}
	// The marked row shows the hinted box's square in reverse video.
	marked := false
	for _, ln := range u.playLines() {
		if strings.Contains(ln, "\x1b[7m") {
			marked = true
		}
	}
	if !marked {
		t.Error("no box marked on the board")
	}

	// A wrong push (Up Right Up: the box at row 7 goes up, still solvable):
	// the hint is cleared by the move and comes back on the next h.
	for _, k := range []byte{'w', 'd', 'w'} {
		u.handleKey([]byte{k})
	}
	if u.hintMsg != "" {
		t.Errorf("move did not clear the hint: %q", u.hintMsg)
	}
	u.handleKey([]byte{'h'})
	if !strings.HasPrefix(u.hintMsg, "hint: push the box at row ") {
		t.Errorf("after a wrong push: hintMsg = %q; want a hint", u.hintMsg)
	}

	// From the start, Up Up Up Right Down pushes a box into a frozen
	// corner: the position is dead and the hint says so.
	u2 := &ui{sel: 1}
	u2.startLevel(1)
	for _, k := range []byte{'w', 'w', 'w', 'd', 's'} {
		u2.handleKey([]byte{k})
	}
	u2.handleKey([]byte{'h'})
	if u2.hintMsg != "no solution from here: u undo, r restart" {
		t.Errorf("dead position: hintMsg = %q", u2.hintMsg)
	}
	// Undo brings the hint back.
	for i := 0; i < 5; i++ {
		u2.handleKey([]byte{'u'})
	}
	u2.handleKey([]byte{'h'})
	if !strings.HasPrefix(u2.hintMsg, "hint: push the box at row ") {
		t.Errorf("after undo: hintMsg = %q; want a hint", u2.hintMsg)
	}
}

// Solving a level of a play file records its best result, and the list
// marks solved levels with ✓ and the best moves.
func TestProgressMarksSolvedLevels(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "t.xsb")
	if err := os.WriteFile(path, []byte("#####\n#@$.#\n#####\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lvs, err := xsb.Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, l := range lvs {
		if err := xsb.Validate(path, i+1, l); err != nil {
			t.Fatal(err)
		}
	}
	src := fileSource{path: path, levels: lvs}
	u := &ui{sel: 1, src: src, store: progress.Open(src.Key())}
	u.startLevel(1)
	u.handleKey([]byte{'d'}) // the one push solves it
	if !u.board.Solved() {
		t.Fatal("board not solved after Right")
	}
	if best, ok := u.store.Best(1); !ok || best != 1 {
		t.Errorf("Best(1) = %d, %v; want 1, true", best, ok)
	}
	if err := u.store.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(t.TempDir()))
	_ = entries
	if err != nil {
		t.Fatal(err)
	}

	// The list marks the solved level.
	lines := u.listLines()
	found := ""
	for _, ln := range lines {
		if strings.Contains(ln, "✓") {
			found = ln
		}
	}
	if found == "" {
		t.Fatal("list shows no ✓ mark")
	}
	if !strings.Contains(found, "best 1 moves") {
		t.Errorf("mark line = %q; want it to carry 'best 1 moves'", found)
	}
	// And the title names the file.
	if !strings.Contains(lines[0], "t.xsb") {
		t.Errorf("title = %q; want the file name", lines[0])
	}
}
