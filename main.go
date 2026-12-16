// Command qwenban is a Sokoban game for the terminal: the first 100
// Boxoban puzzles, pushed box by box with the keyboard, with undo and
// restart, from the first puzzle to the last.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"qwenban/game"
	"qwenban/levels"
	"qwenban/tui"
)

// version is the game's version; the v0.1.0 release builds this binary.
const version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "qwenban:", err)
		os.Exit(1)
	}
}

// run parses the command line and plays. level stays 0 only when no
// --level was given: then the level list opens. An explicit --level N
// must be within 1-100 (GOAL), checked before the terminal is touched.
func run(args []string) error {
	headless := false
	level := 0
	haveLevel := false
	moves := ""
	haveMoves := false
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
		default:
			return fmt.Errorf("unknown argument %q", arg)
		}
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
		return runHeadless(level, moves)
	}
	return tui.Run(level)
}

// runHeadless plays moves on level n and prints the final board with
// "solved" or "not solved" as its last line.
func runHeadless(level int, moves string) error {
	rows, err := levels.Level(level)
	if err != nil {
		return err
	}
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
