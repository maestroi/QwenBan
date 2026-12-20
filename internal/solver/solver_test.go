package solver

import (
	"strings"
	"testing"

	"github.com/openloop/qwenban/internal/game"
)

func replay(t *testing.T, rows []string, sol string) {
	t.Helper()
	g, err := game.Parse(rows)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, r := range sol {
		switch strings.ToLower(string(r)) {
		case "l":
			g.Move(game.Left)
		case "u":
			g.Move(game.Up)
		case "r":
			g.Move(game.Right)
		case "d":
			g.Move(game.Down)
		default:
			t.Fatalf("bad move %q in solution", r)
		}
	}
	if !g.Solved() {
		t.Fatalf("solution %q does not solve:\n%s", sol, strings.Join(g.Rows(), "\n"))
	}
}

func TestSolveTrivial(t *testing.T) {
	rows := []string{"#####", "#@$.#", "#####"}
	res, ok, err := SolveRows(rows)
	if err != nil || !ok {
		t.Fatalf("SolveRows: ok=%v err=%v", ok, err)
	}
	if res.Solution != "R" {
		t.Fatalf("solution = %q, want R", res.Solution)
	}
	if res.First.Row != 2 || res.First.Col != 3 || res.First.Dir != 'r' {
		t.Fatalf("first push = %+v, want row 2 col 3 r", res.First)
	}
	replay(t, rows, res.Solution)
}

func TestSolveUnsolvable(t *testing.T) {
	rows := []string{"#####", "#@# #", "#$ .#", "#####"}
	_, ok, err := SolveRows(rows)
	if err != nil || ok {
		t.Fatalf("unsolvable: ok=%v err=%v", ok, err)
	}
}

func TestSolveLevel1(t *testing.T) {
	rows := []string{
		"##########",
		"###    . #",
		"## .   $.#",
		"##    .$ #",
		"#####    #",
		"####   ###",
		"##### $###",
		"#####$ ###",
		"#####@####",
		"##########",
	}
	res, ok, err := SolveRows(rows)
	if err != nil || !ok {
		t.Fatalf("SolveRows: ok=%v err=%v", ok, err)
	}
	replay(t, rows, res.Solution)
}
