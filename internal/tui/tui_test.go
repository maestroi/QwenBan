package tui

import (
	"strings"
	"testing"

	"qwenban/internal/levelset"
	"qwenban/internal/progress"
	"qwenban/internal/sokoban"
)

func builtinSession(t *testing.T) *session {
	t.Helper()
	s := &session{set: levelset.Builtin(), best: map[int]progress.Result{}}
	g, err := sokoban.NewLevel(s.set.Levels[0])
	if err != nil {
		t.Fatal(err)
	}
	s.g = g
	s.level = 1
	s.m = modePlay
	return s
}

func TestRenderPlayShowsFullBoard(t *testing.T) {
	s := builtinSession(t)
	var b strings.Builder
	renderPlay(&b, s)
	str := b.String()
	for i, row := range s.g.Rows() {
		if !strings.Contains(str, row) {
			t.Errorf("board row %d %q missing from screen", i+1, row)
		}
	}
	if !strings.Contains(str, "Level 1/100  moves 0  pushes 0") {
		t.Errorf("status line missing: %q", str)
	}
	if !strings.Contains(str, legend) {
		t.Errorf("legend missing: %q", str)
	}
}

func TestRenderPlaySolvedLine(t *testing.T) {
	s := builtinSession(t)
	s.g.Move(sokoban.Up) // one push
	var b strings.Builder
	renderPlay(&b, s)
	if strings.Contains(b.String(), "Solved in") {
		t.Error("solved line shown before solving")
	}
}

func TestRenderPlayHintNamesPushAndMarksBox(t *testing.T) {
	s := builtinSession(t)
	// Level 1's first push: the box at row 8, column 6 (1-based), upwards.
	s.hint = &hint{box: sokoban.Pos{R: 7, C: 5}, dir: sokoban.Up}
	var b strings.Builder
	renderPlay(&b, s)
	str := b.String()
	if !strings.Contains(str, "hint: push the box at row 8, column 6 up") {
		t.Errorf("hint line missing: %q", str)
	}
	if !strings.Contains(str, "####& ###") {
		t.Errorf("hint box not marked on the board: %q", str)
	}
}

func TestRenderPlayNoSolutionLine(t *testing.T) {
	s := builtinSession(t)
	s.noSol = true
	var b strings.Builder
	renderPlay(&b, s)
	if !strings.Contains(b.String(), "no solution from here: u undo, r restart") {
		t.Errorf("no-solution line missing: %q", b.String())
	}
}

func TestRenderListWindowEndsAtLastLevel(t *testing.T) {
	s := builtinSession(t)
	s.m = modeList
	s.sel = 99
	var b strings.Builder
	renderList(&b, s, 12) // small terminal, selection on level 100
	str := b.String()
	if !strings.Contains(str, "> 100") {
		t.Errorf("last level not marked selected: %q", str)
	}
	if !strings.Contains(str, "Enter play") {
		t.Errorf("footer missing: %q", str)
	}
}

func TestRenderListWindowStartsAtFirstLevel(t *testing.T) {
	s := builtinSession(t)
	s.m = modeList
	var b strings.Builder
	renderList(&b, s, 12)
	str := b.String()
	if !strings.Contains(str, ">   1") {
		t.Errorf("first level not marked selected: %q", str)
	}
	if strings.Contains(str, "> 100") {
		t.Errorf("last level visible in a small window: %q", str)
	}
}

func TestRenderListShowsProgressMarks(t *testing.T) {
	s := builtinSession(t)
	s.m = modeList
	s.best[1] = progress.Result{Moves: 23, Pushes: 15}
	var b strings.Builder
	renderList(&b, s, 40)
	str := b.String()
	if !strings.Contains(str, ">   1  ✓ best 23 moves") {
		t.Errorf("progress mark missing: %q", str)
	}
	if !strings.HasPrefix(str, "qwenban - Boxoban levels 1-100\n") {
		t.Errorf("title missing: %q", str)
	}
}

func TestRenderListTitleIsSetName(t *testing.T) {
	s := &session{set: &levelset.Set{Name: "levels.xsb"}, best: map[int]progress.Result{}}
	var b strings.Builder
	renderList(&b, s, 40)
	if !strings.HasPrefix(b.String(), "qwenban - levels.xsb\n") {
		t.Errorf("title missing: %q", b.String())
	}
}
