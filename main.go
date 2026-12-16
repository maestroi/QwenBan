// Command qwenban is a Sokoban game over SSH: 100 built-in Boxoban puzzles,
// played in the terminal with the keyboard, with undo and restart.
package main

import (
	"fmt"
	"os"
	"strconv"

	"qwenban/internal/levels"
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
		return fmt.Errorf("level list not implemented yet")
	}
	if level < 1 || level > levels.Count() {
		return fmt.Errorf("level %d out of range 1-%d", level, levels.Count())
	}
	if headless || moves != "" {
		return fmt.Errorf("headless playback not implemented yet")
	}
	return fmt.Errorf("playing not implemented yet")
}
