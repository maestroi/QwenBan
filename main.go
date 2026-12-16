// Command qwenban is a Sokoban game for the terminal: 100 built-in levels
// from DeepMind's Boxoban set, played with the keyboard over SSH.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"qwenban/internal/game"
	"qwenban/internal/levels"
)

// version is the program version. Release builds stamp it with
// -ldflags "-X main.version=<tag without v>".
var version = "0.1.0"

// usage is the one-screen help printed by --help and -h.
const usage = `qwenban — Sokoban in your terminal (100 levels)

Keys:  arrows or WASD move   u undo   r restart   Esc back   q quit
       in the level list: Up/Down or W/S select, Enter plays
Flags: --level N     start at level N (level range 1..100, 1 = first puzzle)
       --headless    print the final board and "solved", no terminal
       --moves STR   apply moves (letters l u r d, either case)
       --version     print the version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is the whole program; it returns the exit code. Every error is one
// line on stderr with exit code 1, never a panic.
func run(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	var (
		level    = 0
		levelSet bool
		moves    string
		headless bool
		wantVer  bool
		wantHelp bool
	)
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--version":
			wantVer = true
		case "--help", "-h":
			wantHelp = true
		case "--headless":
			headless = true
		case "--level":
			if i+1 >= len(args) {
				return fail(stderr, "flag --level needs a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fail(stderr, "invalid --level %q: not a number", args[i])
			}
			level, levelSet = n, true
		case "--moves":
			if i+1 >= len(args) {
				return fail(stderr, "flag --moves needs a string")
			}
			i++
			moves = args[i]
		default:
			return fail(stderr, "unknown flag %q", a)
		}
	}
	if wantHelp {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if wantVer {
		fmt.Fprintln(stdout, version)
		return 0
	}
	if levelSet && (level < 1 || level > levels.Count()) {
		return fail(stderr, "level %d out of range 1..%d", level, levels.Count())
	}
	if headless {
		if !levelSet {
			return fail(stderr, "--headless needs --level")
		}
		return headlessPlay(level, moves, stdout, stderr)
	}
	return playTUI(level, levelSet, stdin, stdout)
}

// fail prints one error line and returns exit code 1.
func fail(w io.Writer, format string, a ...any) int {
	fmt.Fprintf(w, "qwenban: "+format+"\n", a...)
	return 1
}

// headlessPlay plays moves on level n without a terminal: it prints the
// final board in the standard characters, then "solved" or "not solved".
// Moves are the letters l u r d, either case; a letter that is no move is
// an error; a blocked move does nothing, as in the game.
func headlessPlay(level int, moves string, stdout, stderr io.Writer) int {
	for i := 0; i < len(moves); i++ {
		if _, ok := game.DirOf(moves[i]); !ok {
			return fail(stderr, "%q is not a move letter (use l u r d, either case)", moves[i])
		}
	}
	rows, err := levels.Get(level)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	b, err := game.Load(rows)
	if err != nil {
		return fail(stderr, "level %d: %v", level, err)
	}
	for i := 0; i < len(moves); i++ {
		d, _ := game.DirOf(moves[i])
		b.Move(d)
	}
	for _, r := range b.Render() {
		fmt.Fprintln(stdout, r)
	}
	if b.Solved() {
		fmt.Fprintln(stdout, "solved")
	} else {
		fmt.Fprintln(stdout, "not solved")
	}
	return 0
}
