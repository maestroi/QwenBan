package main

import (
	"fmt"
	"strings"
)

// dirOf maps one Sokoban solution letter to a direction. Upper case marks a
// push in the usual notation; the game works out pushes itself, so case does
// not change the direction.
func dirOf(c byte) (dx, dy int, ok bool) {
	switch c {
	case 'l', 'L':
		return -1, 0, true
	case 'r', 'R':
		return 1, 0, true
	case 'u', 'U':
		return 0, -1, true
	case 'd', 'D':
		return 0, 1, true
	}
	return 0, 0, false
}

// headlessResult plays the move letters on level n and returns the final
// board and whether it is solved. A letter that is no move (into a wall, or a
// push into a wall or another box) does nothing, as in the game. Any character
// outside "l u r d" (in either case, whitespace ignored) is an error.
func headlessResult(n int, moves string) (board []string, solved bool, err error) {
	rows, err := LevelRows(n)
	if err != nil {
		return nil, false, err
	}
	g, err := NewGame(rows)
	if err != nil {
		return nil, false, fmt.Errorf("level %d: %w", n, err)
	}
	for i := 0; i < len(moves); i++ {
		c := moves[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		dx, dy, ok := dirOf(c)
		if !ok {
			return nil, false, fmt.Errorf("bad move %q: moves are l u r d (upper case = push)", c)
		}
		g.Move(dx, dy) // blocked moves do nothing
	}
	return g.Render(), g.Solved(), nil
}

// RunHeadless prints the final board of level n after the moves, then
// "solved" or "not solved" as the last line.
func RunHeadless(n int, moves string) error {
	board, solved, err := headlessResult(n, moves)
	if err != nil {
		return err
	}
	fmt.Println(strings.Join(board, "\n"))
	if solved {
		fmt.Println("solved")
	} else {
		fmt.Println("not solved")
	}
	return nil
}
