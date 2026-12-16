// Command qwenban is a Sokoban game for the terminal: the first 100
// Boxoban puzzles, pushed box by box with the keyboard, with undo and
// restart, from the first puzzle to the last. It also solves levels
// (qwenban solve), plays any standard level file (qwenban play) and
// keeps the best result of every solved level.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"qwenban/game"
	"qwenban/levels"
	"qwenban/progress"
	"qwenban/solver"
	"qwenban/tui"
)

// version is the game's version; the v0.2.0 release builds this binary.
const version = "0.2.0"

// errNoSolution ends runSolve: the solver exhausted every position
// without a solution; main prints the bare line "no solution" and
// exits 1.
var errNoSolution = errors.New("no solution")

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, errNoSolution) {
			fmt.Println("no solution")
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "qwenban:", err)
		os.Exit(1)
	}
}

// run parses the command line and plays. The subcommands solve and
// play take a level file; without them the built-in levels play, and
// level stays 0 only when no --level was given: then the level list
// opens. An explicit --level N must be within the level range (GOAL),
// checked before the terminal is touched.
func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "solve":
			return runSolve(args[1:])
		case "play":
			return runPlay(args[1:])
		}
	}
	headless := false
	level := 0
	haveLevel := false
	moves := ""
	haveMoves := false
	filePath := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--version":
			fmt.Println(version)
			return nil
		case arg == "--headless":
			headless = true
		case arg == "--level":
			if i+1 >= len(args) {
				return fmt.Errorf("--level needs a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("--level: %q is not a number", args[i])
			}
			level = n
			haveLevel = true
		case strings.HasPrefix(arg, "--level="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--level="))
			if err != nil {
				return fmt.Errorf("--level: %q is not a number", arg)
			}
			level = n
			haveLevel = true
		case arg == "--moves":
			if i+1 >= len(args) {
				return fmt.Errorf("--moves needs moves")
			}
			i++
			moves, haveMoves = args[i], true
		case strings.HasPrefix(arg, "--moves="):
			moves, haveMoves = strings.TrimPrefix(arg, "--moves="), true
		case arg == "--file":
			if i+1 >= len(args) {
				return fmt.Errorf("--file needs a level file")
			}
			i++
			filePath = args[i]
		case strings.HasPrefix(arg, "--file="):
			filePath = strings.TrimPrefix(arg, "--file=")
		default:
			return fmt.Errorf("unknown argument %q", arg)
		}
	}
	if filePath != "" && !headless {
		return fmt.Errorf("--file needs --headless")
	}
	if headless && filePath != "" {
		ls, err := levels.ParseFile(filePath)
		if err != nil {
			return err
		}
		if !haveLevel {
			return fmt.Errorf("--headless needs --level N")
		}
		if level < 1 || level > len(ls) {
			return fmt.Errorf("level %d out of range 1-%d", level, len(ls))
		}
		return runHeadless(ls[level-1], moves)
	}
	if haveLevel && (level < 1 || level > levels.Count) {
		return fmt.Errorf("level %d out of range 1-%d", level, levels.Count)
	}
	if haveMoves && !headless {
		return fmt.Errorf("--moves needs --headless")
	}
	if headless {
		if !haveLevel {
			return fmt.Errorf("--headless needs --level N")
		}
		rows, err := levels.Level(level)
		if err != nil {
			return err
		}
		return runHeadless(rows, moves)
	}
	return tui.Run(tui.Source{Title: "qwenban", Levels: levels.All(), Key: progress.Key("")}, level)
}

// runSolve solves the first level of a standard level file and prints
// the solution as one line of l u r d letters, upper case for pushes.
func runSolve(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("solve needs one level file")
	}
	ls, err := levels.ParseFile(args[0])
	if err != nil {
		return err
	}
	v, err := solver.NewBoard(ls[0])
	if err != nil {
		return err
	}
	steps, ok := solver.Solve(v)
	if !ok {
		return errNoSolution
	}
	fmt.Println(solver.Letters(steps))
	return nil
}

// runPlay plays the levels of a standard level file: the list opens
// titled by the file name, or --level N opens that level.
func runPlay(args []string) error {
	filePath := ""
	level := 0
	haveLevel := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--level":
			if i+1 >= len(args) {
				return fmt.Errorf("--level needs a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("--level: %q is not a number", args[i])
			}
			level = n
			haveLevel = true
		case strings.HasPrefix(arg, "--level="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--level="))
			if err != nil {
				return fmt.Errorf("--level: %q is not a number", arg)
			}
			level = n
			haveLevel = true
		default:
			if filePath != "" {
				return fmt.Errorf("play takes one level file, got %q too", arg)
			}
			filePath = arg
		}
	}
	if filePath == "" {
		return fmt.Errorf("play needs a level file")
	}
	ls, err := levels.ParseFile(filePath)
	if err != nil {
		return err
	}
	if haveLevel && (level < 1 || level > len(ls)) {
		return fmt.Errorf("level %d out of range 1-%d", level, len(ls))
	}
	start := 0
	if haveLevel {
		start = level
	}
	return tui.Run(tui.Source{Title: filepath.Base(filePath), Levels: ls, Key: progress.Key(filePath)}, start)
}

// runHeadless plays moves on the rows of one level and prints the final
// board with "solved" or "not solved" as its last line.
func runHeadless(rows []string, moves string) error {
	st, err := game.NewState(rows)
	if err != nil {
		return err
	}
	ds, err := game.ParseMoves(moves)
	if err != nil {
		return err
	}
	for _, d := range ds {
		st.Move(d)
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
