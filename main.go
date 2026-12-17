// qwenban is a Sokoban game for the terminal: the first 100 puzzles of
// DeepMind's Boxoban set, any standard level file, a solver and hints,
// played over SSH with the keyboard.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"qwenban/internal/game"
	"qwenban/internal/levels"
	"qwenban/internal/solver"
)

// version is the program version; the v* release tag matches it.
const version = "0.2.0"

type options struct {
	level    int // 0 = not given
	levelSet bool
	headless bool
	moves    string
	movesSet bool
	version  bool
	file     string   // --file PATH: replay on a level of that file
	files    []string // positional arguments: the level file
}

// parseFlags reads --level N, --headless, --moves STR, --file PATH and
// --version, and collects positional arguments. Unknown flags and bad
// values are errors, reported on one line.
func parseFlags(args []string) (options, error) {
	var o options
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, value, hasValue := strings.Cut(a, "=")
		switch name {
		case "--version":
			o.version = true
		case "--headless":
			o.headless = true
		case "--level":
			if !hasValue {
				if i+1 >= len(args) {
					return o, errors.New("--level needs a number")
				}
				i++
				value = args[i]
			}
			n, err := strconv.Atoi(value)
			if err != nil {
				return o, fmt.Errorf("invalid level %q", value)
			}
			o.level = n
			o.levelSet = true
		case "--moves":
			if !hasValue {
				if i+1 >= len(args) {
					return o, errors.New("--moves needs letters")
				}
				i++
				value = args[i]
			}
			o.moves, o.movesSet = value, true
		case "--file":
			if !hasValue {
				if i+1 >= len(args) {
					return o, errors.New("--file needs a path")
				}
				i++
				value = args[i]
			}
			o.file = value
		default:
			if strings.HasPrefix(a, "-") {
				return o, fmt.Errorf("unknown flag %s", a)
			}
			o.files = append(o.files, a)
		}
	}
	if o.movesSet && !o.headless {
		return o, errors.New("--moves needs --headless")
	}
	if o.file != "" && !o.headless {
		return o, errors.New("--file needs --headless")
	}
	if o.file == "" && o.levelSet && (o.level < 1 || o.level > levels.Count()) {
		return o, fmt.Errorf("level %d out of range (1-%d)", o.level, levels.Count())
	}
	if o.headless {
		if o.file != "" {
			fl, err := levels.ParseFile(o.file)
			if err != nil {
				return o, err
			}
			if o.level == 0 {
				return o, errors.New("--headless needs --level")
			}
			if o.level > len(fl) {
				return o, fmt.Errorf("level %d out of range (1-%d) in %s", o.level, len(fl), o.file)
			}
		} else {
			if o.level == 0 {
				return o, errors.New("--headless needs --level")
			}
		}
		if !o.movesSet {
			return o, errors.New("--headless needs --moves")
		}
	}
	return o, nil
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "solve" || args[0] == "play") {
		sub, rest := args[0], args[1:]
		o, err := parseFlags(rest)
		if err != nil {
			fail(err)
		}
		if len(o.files) != 1 {
			fail(fmt.Errorf("%s needs exactly one level file", sub))
		}
		if err := runSubcommand(sub, o); err != nil {
			fail(err)
		}
		return
	}
	o, err := parseFlags(args)
	if err != nil {
		fail(err)
	}
	if o.version {
		fmt.Printf("qwenban %s\n", version)
		return
	}
	if o.headless {
		if err := runHeadless(o); err != nil {
			fail(err)
		}
		return
	}
	if len(o.files) > 0 {
		fail(fmt.Errorf("unknown command %s (want solve or play)", o.files[0]))
	}
	if err := runTUI(o.level, nil, ""); err != nil {
		fail(err)
	}
}

// fail prints a one-line error and exits 1.
func fail(err error) {
	fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
	os.Exit(1)
}

// runSubcommand runs the solve and play subcommands on one level file.
func runSubcommand(sub string, o options) error {
	fl, err := levels.ParseFile(o.files[0])
	if err != nil {
		return err
	}
	switch sub {
	case "solve":
		return runSolve(fl)
	case "play":
		return runPlay(fl, o)
	}
	return fmt.Errorf("unknown command %s", sub)
}

// runSolve prints the solution of the file's first level as one line of
// move letters (upper case where a box is pushed), or no solution and
// exit 1 when there is none.
func runSolve(fl [][]string) error {
	moves, err := solveFirst(fl)
	if errors.Is(err, solver.ErrNoSolution) {
		fmt.Println("no solution")
		os.Exit(1)
	}
	if err != nil {
		return err
	}
	fmt.Println(moves)
	return nil
}

// solveFirst solves the file's first level.
func solveFirst(fl [][]string) (string, error) {
	_, moves, err := solver.Solve(game.New(fl[0]).Board())
	return moves, err
}

// runPlay opens the TUI on the file's levels, titled by the file name.
func runPlay(fl [][]string, o options) error {
	if o.levelSet && (o.level < 1 || o.level > len(fl)) {
		return fmt.Errorf("level %d out of range (1-%d) in %s", o.level, len(fl), o.files[0])
	}
	return runTUI(o.level, fl, o.files[0])
}

// runHeadless plays o.moves on a level and prints the final board and,
// as the last line, solved or not solved: the built-in level, or the
// level of the --file when given.
func runHeadless(o options) error {
	var rows []string
	var err error
	if o.file != "" {
		fl, perr := levels.ParseFile(o.file)
		if perr != nil {
			return perr
		}
		rows = fl[o.level-1]
	} else {
		rows, err = levels.Level(o.level)
		if err != nil {
			return err
		}
	}
	st := game.New(rows)
	for _, ch := range o.moves {
		dir, ok := moveDir(ch)
		if !ok {
			return fmt.Errorf("invalid move %q (want l u r d)", string(ch))
		}
		st.Move(dir) // blocked moves do nothing, as in the game
	}
	for _, row := range st.Render() {
		fmt.Println(row)
	}
	if st.Solved() {
		fmt.Println("solved")
	} else {
		fmt.Println("not solved")
	}
	return nil
}

// moveDir maps a Sokoban solution letter (either case; upper case marks
// a push, the game works pushes out itself) to a direction.
func moveDir(ch rune) (game.Dir, bool) {
	switch strings.ToLower(string(ch)) {
	case "l":
		return game.Left, true
	case "u":
		return game.Up, true
	case "r":
		return game.Right, true
	case "d":
		return game.Down, true
	}
	return 0, false
}
