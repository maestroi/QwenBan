package main

import (
	"fmt"
	"os"
	"strings"
)

// moveDir maps a solution letter to a direction. Solution letters are the
// Sokoban letters l u r d in either case; upper case marks a push, but the
// game works out pushes itself, so case does not change the meaning.
func moveDir(c byte) (dx, dy int, ok bool) {
	switch c {
	case 'l', 'L':
		return -1, 0, true
	case 'u', 'U':
		return 0, -1, true
	case 'r', 'R':
		return 1, 0, true
	case 'd', 'D':
		return 0, 1, true
	}
	return 0, 0, false
}

// applyMoves plays the solution letters on level n. It returns the final
// board rows and whether the level is solved. A letter that is no move
// gives an error; a blocked move does nothing, as in the game.
func applyMoves(n int, moves string) ([]string, bool, error) {
	b, err := Level(n)
	if err != nil {
		return nil, false, err
	}
	g := NewGame(b)
	for i := 0; i < len(moves); i++ {
		dx, dy, ok := moveDir(moves[i])
		if !ok {
			return nil, false, fmt.Errorf("bad move %q: want l u r d (any case)", string(moves[i]))
		}
		g.Move(dx, dy) // blocked moves do nothing
	}
	return g.Board().Render(), g.Solved(), nil
}

// runHeadless plays level n with the given moves and prints the final
// board, then "solved" or "not solved" as the last line. Exit code 0;
// bad input gives a one-line error and exit 1 (handled by the caller).
func runHeadless(n int, moves string) (int, error) {
	rows, solved, err := applyMoves(n, moves)
	if err != nil {
		return 1, err
	}
	out := strings.Join(rows, "\n")
	if solved {
		out += "\nsolved"
	} else {
		out += "\nnot solved"
	}
	fmt.Fprintln(os.Stdout, out)
	return 0, nil
}
