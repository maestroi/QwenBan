// Command qwenban is a Sokoban game over SSH: 100 built-in Boxoban puzzles,
// played in the terminal with the keyboard, with undo and restart.
package main

import (
	"fmt"
	"os"
	"strconv"

	"qwenban/internal/levels"
	"qwenban/internal/sokoban"
	"qwenban/internal/tui"
)

// version is stamped at release build time with -ldflags "-X main.version=…".
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "qwenban:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	level := 0
	haveLevel := false
	headless := false
	moves := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			fmt.Println(version)
			return nil
		case "--level":
			if i+1 >= len(args) {
				return fmt.Errorf("--level needs a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("--level wants a number, got %q", args[i])
			}
			level, haveLevel = n, true
		case "--headless":
			headless = true
		case "--moves":
			if i+1 >= len(args) {
				return fmt.Errorf("--moves needs letters l u r d")
			}
			i++
			moves = args[i]
		default:
			return fmt.Errorf("unknown flag %q", args[i])
		}
	}
	if !haveLevel {
		if headless || moves != "" {
			return fmt.Errorf("--headless and --moves need --level N")
		}
		return tui.Run(0)
	}
	if level < 1 || level > levels.Count() {
		return fmt.Errorf("level %d out of range 1-%d", level, levels.Count())
	}
	if headless || moves != "" {
		dirs, err := parseMoves(moves)
		if err != nil {
			return err
		}
		return playHeadless(level, dirs)
	}
	return tui.Run(level)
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

// playHeadless plays the moves on the level (a blocked move does nothing, as
// in the game), prints the final board in the standard characters and the
// outcome as its last line.
func playHeadless(level int, dirs []sokoban.Dir) error {
	g, err := sokoban.NewLevel(levels.All()[level-1])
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
