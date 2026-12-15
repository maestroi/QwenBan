package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// RunHeadless plays level n with the move string moves (l u r d, either
// case) and prints the board rows then "solved" or "not solved" to stdout.
func RunHeadless(n int, moves string) error {
	return runHeadless(n, moves, os.Stdout)
}

func runHeadless(n int, moves string, out io.Writer) error {
	text, err := Level(n)
	if err != nil {
		return err
	}
	return playMoves(text, moves, out)
}

// RunHeadlessFile replays moves on the first level of the level file FILE
// (M6 contract from checks/m6.sh) and prints the same board + verdict shape.
func RunHeadlessFile(path, moves string) error {
	return runHeadlessFile(path, moves, os.Stdout)
}

func runHeadlessFile(path, moves string, out io.Writer) error {
	levels, err := ParseLevels(path)
	if err != nil {
		return err
	}
	return playMoves(levels[0], moves, out)
}

// playMoves replays moves on one level text through the real rules engine
// (game.go) and prints the board rows then the verdict.
func playMoves(text, moves string, out io.Writer) error {
	g, err := NewGame(text)
	if err != nil {
		return err
	}
	for _, c := range strings.ToLower(moves) {
		d, ok := dirFromRune(c)
		if !ok {
			return fmt.Errorf("invalid move %q: want l, u, r or d", c)
		}
		g.Move(d) // blocked moves are legal input: no change, no error
	}
	for _, row := range g.Rows() {
		fmt.Fprintln(out, row)
	}
	if g.Solved() {
		fmt.Fprintln(out, "solved")
	} else {
		fmt.Fprintln(out, "not solved")
	}
	return nil
}

func dirFromRune(c rune) (Direction, bool) {
	switch c {
	case 'l':
		return DirLeft, true
	case 'u':
		return DirUp, true
	case 'r':
		return DirRight, true
	case 'd':
		return DirDown, true
	}
	return DirLeft, false
}
