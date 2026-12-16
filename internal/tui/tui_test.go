package tui

import (
	"strings"
	"testing"

	"qwenban/internal/levels"
	"qwenban/internal/sokoban"
)

func TestRenderPlayShowsFullBoard(t *testing.T) {
	g, err := sokoban.NewLevel(levels.All()[0])
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	renderPlay(&b, g, 1, levels.Count())
	s := b.String()
	for i, row := range g.Rows() {
		if !strings.Contains(s, row) {
			t.Errorf("board row %d %q missing from screen", i+1, row)
		}
	}
	if !strings.Contains(s, "Level 1/100  moves 0  pushes 0") {
		t.Errorf("status line missing: %q", s)
	}
	if !strings.Contains(s, legend) {
		t.Errorf("legend missing: %q", s)
	}
}

func TestRenderPlaySolvedLine(t *testing.T) {
	g, err := sokoban.NewLevel(levels.All()[0])
	if err != nil {
		t.Fatal(err)
	}
	g.Move(sokoban.Up) // one push
	var b strings.Builder
	// Not solved yet: plain status line.
	renderPlay(&b, g, 1, levels.Count())
	if strings.Contains(b.String(), "Solved in") {
		t.Error("solved line shown before solving")
	}
}

func TestRenderListWindowEndsAtLastLevel(t *testing.T) {
	var b strings.Builder
	renderList(&b, 99, 12) // small terminal, selection on level 100
	s := b.String()
	if !strings.Contains(s, "> 100") {
		t.Errorf("last level not marked selected: %q", s)
	}
	if !strings.Contains(s, "Enter play") {
		t.Errorf("footer missing: %q", s)
	}
}

func TestRenderListWindowStartsAtFirstLevel(t *testing.T) {
	var b strings.Builder
	renderList(&b, 0, 12)
	s := b.String()
	if !strings.Contains(s, ">   1") {
		t.Errorf("first level not marked selected: %q", s)
	}
	if strings.Contains(s, "> 100") {
		t.Errorf("last level visible in a small window: %q", s)
	}
}
