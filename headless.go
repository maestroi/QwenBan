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
