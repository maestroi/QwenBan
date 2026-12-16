// Command qwenban is a Sokoban game for the terminal: 100 puzzles from
// DeepMind's Boxoban set, played with the keyboard.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"

	"qwenban/game"
	"qwenban/levels"
	"qwenban/ui"
)

// version is the game's version; it matches CHANGELOG.md and the v0.1.0 tag.
const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

// run parses arguments and dispatches. It returns the process exit code;
// every failure path is a one-line error, never a panic.
func run(args []string) int {
	levelFlag := 0 // 0 = not given
	wantHeadless := false
	moves := ""
	wantVersion := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--version":
			wantVersion = true
		case a == "--headless":
			wantHeadless = true
		case strings.HasPrefix(a, "--level="):
			n, err := strconv.Atoi(a[len("--level="):])
			if err != nil {
				return errline("bad --level value %q", a[len("--level="):])
			}
			levelFlag = n
		case a == "--level":
			if i+1 >= len(args) {
				return errline("--level needs a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return errline("bad --level value %q", args[i])
			}
			levelFlag = n
		case strings.HasPrefix(a, "--moves="):
			moves = a[len("--moves="):]
		case a == "--moves":
			if i+1 >= len(args) {
				return errline("--moves needs a string")
			}
			i++
			moves = args[i]
		default:
			return errline("unknown argument %q", a)
		}
	}
	if wantVersion {
		fmt.Println(version)
		return 0
	}
	if moves != "" && !wantHeadless {
		return errline("--moves is only used with --headless")
	}
	if wantHeadless && levelFlag == 0 {
		return errline("--headless needs --level")
	}
	if levelFlag != 0 && (levelFlag < 1 || levelFlag > levels.Count) {
		return errline("level %d out of range 1-%d", levelFlag, levels.Count)
	}
	if wantHeadless {
		return headless(os.Stdout, levelFlag, moves)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errline("no terminal; use --headless")
	}
	if err := ui.Run(levelFlag); err != nil {
		return errline("%v", err)
	}
	return 0
}

// headless plays moves on level n and prints the final board, then
// "solved" or "not solved" as the last line.
func headless(w io.Writer, level int, moves string) int {
	rows, err := levels.Rows(level)
	if err != nil {
		return errline("%v", err)
	}
	g, err := game.New(rows)
	if err != nil {
		return errline("%v", err)
	}
	for i := 0; i < len(moves); i++ {
		d, ok := game.DirFromLetter(moves[i])
		if !ok {
			return errline("%q is not a move letter (use l u r d)", moves[i])
		}
		g.Move(d) // a blocked move does nothing
	}
	for _, row := range g.Rows() {
		fmt.Fprintln(w, row)
	}
	if g.Solved() {
		fmt.Fprintln(w, "solved")
	} else {
		fmt.Fprintln(w, "not solved")
	}
	return 0
}

func errline(format string, a ...any) int {
	fmt.Fprintf(os.Stderr, "qwenban: "+format+"\n", a...)
	return 1
}
