// Command qwenban is a Sokoban game for the terminal: 100 built-in levels
// from DeepMind's Boxoban set, played with the keyboard over SSH. It also
// solves levels (`solve`), plays standard level files (`play`), hints the
// next push (`h`) and keeps each solved level's best result between
// sessions.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"qwenban/internal/game"
	"qwenban/internal/levels"
	"qwenban/internal/solve"
	"qwenban/internal/xsb"
)

// version is the program version. Release builds stamp it with
// -ldflags "-X main.version=<tag without v>".
var version = "0.2.0"

// usage is the one-screen help printed by --help and -h.
const usage = `qwenban — Sokoban in your terminal (100 built-in levels)

Usage: qwenban [flags]     play the 100 built-in levels
       qwenban play FILE   play the levels of a standard Sokoban file
       qwenban solve FILE  print a solution for the file's first level

Keys:  arrows or WASD move   h hint   u undo   r restart   Esc back   q quit
       in the level list: Up/Down or W/S select, Enter plays
Flags: --level N     start at level N (built-in range 1..100, 1 = first puzzle)
       --file F      level file for --headless (play level N of F)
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
	if len(args) > 0 {
		switch args[0] {
		case "solve":
			return solveCmd(args[1:], stdout, stderr)
		case "play":
			return playCmd(args[1:], stdin, stdout, stderr)
		}
	}
	var (
		level    = 0
		levelSet bool
		moves    string
		headless bool
		file     string
		fileSet  bool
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
		case "--file":
			if i+1 >= len(args) {
				return fail(stderr, "flag --file needs a string")
			}
			i++
			file, fileSet = args[i], true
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
	if headless {
		if !levelSet {
			return fail(stderr, "--headless needs --level")
		}
		if fileSet {
			return headlessPlayFile(file, level, moves, stdout, stderr)
		}
		if level < 1 || level > levels.Count() {
			return fail(stderr, "level %d out of range 1..%d", level, levels.Count())
		}
		return headlessPlay(level, moves, stdout, stderr)
	}
	if fileSet {
		return fail(stderr, "--file needs --headless")
	}
	if levelSet && (level < 1 || level > levels.Count()) {
		return fail(stderr, "level %d out of range 1..%d", level, levels.Count())
	}
	return playTUI(builtin{}, level, levelSet, stdin, stdout)
}

// fail prints one error line and returns exit code 1.
func fail(w io.Writer, format string, a ...any) int {
	fmt.Fprintf(w, "qwenban: "+format+"\n", a...)
	return 1
}

// solveCmd implements `qwenban solve FILE`: it validates every level of the
// file up front (one-line errors, exit 1), then solves the first level and
// prints a solution as one line of l u r d letters (upper case for pushes),
// exit 0; a position without a solution prints "no solution", exit 1.
func solveCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		return fail(stderr, "solve needs one level file")
	}
	lvs, err := xsb.Parse(args[0])
	if err != nil {
		return fail(stderr, "%v", err)
	}
	for i, l := range lvs {
		if err := xsb.Validate(args[0], i+1, l); err != nil {
			return fail(stderr, "%v", err)
		}
	}
	b, err := game.Load(lvs[0].Rows)
	if err != nil {
		return fail(stderr, "%s level 1: %v", args[0], err)
	}
	res, ok := solve.SolveBoard(b.Pos())
	if !ok {
		fmt.Fprintln(stdout, "no solution")
		return 1
	}
	fmt.Fprintln(stdout, res.Moves)
	return 0
}

// playCmd implements `qwenban play FILE`: it validates the whole file up
// front (one-line errors, exit 1) and opens the level list for its levels.
func playCmd(args []string, stdin *os.File, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		return fail(stderr, "play needs one level file")
	}
	lvs, err := xsb.Parse(args[0])
	if err != nil {
		return fail(stderr, "%v", err)
	}
	for i, l := range lvs {
		if err := xsb.Validate(args[0], i+1, l); err != nil {
			return fail(stderr, "%v", err)
		}
	}
	return playTUI(fileSource{path: args[0], levels: lvs}, 0, false, stdin, stdout)
}

// headlessPlay plays moves on built-in level n without a terminal: it
// prints the final board in the standard characters, then "solved" or
// "not solved". Moves are the letters l u r d, either case; a letter that
// is no move is an error; a blocked move does nothing, as in the game.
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
	return finishPlay(b, moves, stdout)
}

// headlessPlayFile is headlessPlay for level n of a level file.
func headlessPlayFile(path string, level int, moves string, stdout, stderr io.Writer) int {
	for i := 0; i < len(moves); i++ {
		if _, ok := game.DirOf(moves[i]); !ok {
			return fail(stderr, "%q is not a move letter (use l u r d, either case)", moves[i])
		}
	}
	lvs, err := xsb.Parse(path)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	for i, l := range lvs {
		if err := xsb.Validate(path, i+1, l); err != nil {
			return fail(stderr, "%v", err)
		}
	}
	if level < 1 || level > len(lvs) {
		return fail(stderr, "level %d out of range 1..%d", level, len(lvs))
	}
	b, err := game.Load(lvs[level-1].Rows)
	if err != nil {
		return fail(stderr, "%s level %d: %v", path, level, err)
	}
	return finishPlay(b, moves, stdout)
}

// finishPlay applies the moves to the board and prints it with the outcome.
func finishPlay(b *game.Board, moves string, stdout io.Writer) int {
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
