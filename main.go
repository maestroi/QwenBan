// Command qwenban is a Sokoban game over SSH: 100 built-in Boxoban puzzles,
// played in the terminal with the keyboard, with undo, restart, hints, a
// solver (`qwenban solve FILE`), your own level files (`qwenban play
// FILE`), and progress kept between sessions.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"qwenban/internal/levelset"
	"qwenban/internal/sokoban"
	"qwenban/internal/solver"
	"qwenban/internal/tui"
)

// version is stamped at release build time with -ldflags "-X main.version=…".
var version = "dev"

// errNoSolution makes main print `no solution` (stdout) and exit 1.
var errNoSolution = errors.New("no solution")

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, errNoSolution) {
		fmt.Println("no solution")
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "qwenban:", err)
		os.Exit(1)
	}
}

// flags are the options shared by the built-in and the level-file forms.
type flags struct {
	level     int
	haveLevel bool
	headless  bool
	moves     string
	version   bool
}

func run(args []string) error {
	if len(args) > 0 && (args[0] == "solve" || args[0] == "play") {
		return runWithFile(args)
	}
	f, err := parseFlags(args)
	if err != nil {
		return err
	}
	if f.version {
		fmt.Println(version)
		return nil
	}
	set := levelset.Builtin()
	if !f.haveLevel {
		if f.headless || f.moves != "" {
			return fmt.Errorf("--headless and --moves need --level N")
		}
		return tui.Run(set, 0)
	}
	if f.level < 1 || f.level > len(set.Levels) {
		return fmt.Errorf("level %d out of range 1-%d", f.level, len(set.Levels))
	}
	if f.headless || f.moves != "" {
		dirs, err := parseMoves(f.moves)
		if err != nil {
			return err
		}
		return playHeadless(set.Levels[f.level-1], dirs)
	}
	return tui.Run(set, f.level)
}

// runWithFile handles `qwenban solve FILE` and `qwenban play FILE [flags]`.
func runWithFile(args []string) error {
	cmd := args[0]
	if len(args) < 2 || strings.HasPrefix(args[1], "-") {
		return fmt.Errorf("%s needs a level file", cmd)
	}
	set, err := levelset.LoadFile(args[1])
	if err != nil {
		return err
	}
	f, err := parseFlags(args[2:])
	if err != nil {
		return err
	}
	if f.version {
		fmt.Println(version)
		return nil
	}
	if cmd == "solve" {
		if f.haveLevel || f.headless || f.moves != "" {
			return fmt.Errorf("solve takes only a level file")
		}
		steps, err := solver.SolveRows(set.Levels[0])
		if err != nil {
			if errors.Is(err, solver.ErrNoSolution) {
				return errNoSolution
			}
			return err
		}
		fmt.Println(solver.Steps(steps))
		return nil
	}
	// play
	if !f.haveLevel {
		if f.headless || f.moves != "" {
			return fmt.Errorf("--headless and --moves need --level N")
		}
		return tui.Run(set, 0)
	}
	if f.level < 1 || f.level > len(set.Levels) {
		return fmt.Errorf("level %d out of range 1-%d", f.level, len(set.Levels))
	}
	if f.headless || f.moves != "" {
		dirs, err := parseMoves(f.moves)
		if err != nil {
			return err
		}
		return playHeadless(set.Levels[f.level-1], dirs)
	}
	return tui.Run(set, f.level)
}

func parseFlags(args []string) (flags, error) {
	var f flags
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			f.version = true
		case "--level":
			if i+1 >= len(args) {
				return f, fmt.Errorf("--level needs a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return f, fmt.Errorf("--level wants a number, got %q", args[i])
			}
			f.level, f.haveLevel = n, true
		case "--headless":
			f.headless = true
		case "--moves":
			if i+1 >= len(args) {
				return f, fmt.Errorf("--moves needs letters l u r d")
			}
			i++
			f.moves = args[i]
		default:
			return f, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	return f, nil
}

// parseMoves reads the standard Sokoban solution letters l u r d, either case
// (upper case marks a push, as solutions are usually written; the game works
// out pushes itself). Any other letter is an error.
func parseMoves(s string) ([]sokoban.Dir, error) {
	var out []sokoban.Dir
	for i := 0; i < len(s); i++ {
		var d sokoban.Dir
		switch s[i] {
		case 'l', 'L':
			d = sokoban.Left
		case 'u', 'U':
			d = sokoban.Up
		case 'r', 'R':
			d = sokoban.Right
		case 'd', 'D':
			d = sokoban.Down
		default:
			return nil, fmt.Errorf("not a move: %q at position %d", s[i], i+1)
		}
		out = append(out, d)
	}
	return out, nil
}

// playHeadless plays the moves on the level's rows (a blocked move does
// nothing, as in the game), prints the final board in the standard characters
// and the outcome as its last line.
func playHeadless(rows string, dirs []sokoban.Dir) error {
	g, err := sokoban.NewLevel(rows)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		g.Move(d)
	}
	for _, r := range g.Rows() {
		fmt.Println(r)
	}
	if g.Solved() {
		fmt.Println("solved")
	} else {
		fmt.Println("not solved")
	}
	return nil
}
