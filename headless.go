package main

import (
	"fmt"
	"strings"
)

// RunHeadless plays moves on built-in level n without a terminal: it prints
// the final board rows and, as the last line, "solved" or "not solved".
// Moves are the standard Sokoban letters l u r d, either case; a letter
// that is no move gives a one-line error and exit code 1. A blocked move
// does nothing, as in the game.
func RunHeadless(level int, moves string) (string, int) {
	rows, err := Level(level)
	if err != nil {
		return "qwenban: " + err.Error() + "\n", 1
	}
	return runHeadlessRows(rows, moves)
}

// runHeadlessRows plays moves on the given rows and prints the result.
func runHeadlessRows(rows []string, moves string) (string, int) {
	board, err := NewBoard(rows)
	if err != nil {
		return "qwenban: " + err.Error() + "\n", 1
	}
	for i := 0; i < len(moves); i++ {
		d, ok := parseDir(moves[i])
		if !ok {
			return fmt.Sprintf("qwenban: invalid move %q in --moves\n", moves[i]), 1
		}
		board.Move(d)
	}
	var sb strings.Builder
	for _, row := range board.Draw() {
		sb.WriteString(row)
		sb.WriteByte('\n')
	}
	if board.Solved() {
		sb.WriteString("solved\n")
	} else {
		sb.WriteString("not solved\n")
	}
	return sb.String(), 0
}
