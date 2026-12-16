package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// version is the game's version. The release workflow builds with
// -ldflags "-X main.version=<tag>" so that --version prints the tag; a plain
// `go build -o qwenban .` gets this default.
var version = "0.1.0"

// fail prints one error line and exits 1, as GOAL.md requires for bad input.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "qwenban: "+format+"\n", args...)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	showVersion, headless := false, false
	level, levelSet := 0, false
	moves, movesSet := "", false

	for i := 0; i < len(args); i++ {
		a := args[i]
		name, value, hasValue := strings.Cut(a, "=")
		switch name {
		case "--version", "-version":
			showVersion = true
		case "--headless", "-headless":
			headless = true
		case "--level", "-level":
			if !hasValue {
				i++
				if i >= len(args) {
					fail("--level needs a number")
				}
				value = args[i]
			}
			n, err := strconv.Atoi(value)
			if err != nil {
				fail("invalid level %q: want a number 1-%d", value, numLevels)
			}
			level, levelSet = n, true
		case "--moves", "-moves":
			if !hasValue {
				i++
				if i >= len(args) {
					fail("--moves needs move letters")
				}
				value = args[i]
			}
			moves, movesSet = value, true
		default:
			fail("unknown flag %q", a)
		}
	}

	if showVersion {
		fmt.Printf("qwenban %s\n", version)
		return
	}
	if levelSet {
		if _, err := LevelRows(level); err != nil { // range check before anything else
			fail("%s", err)
		}
	}
	if headless {
		if !levelSet {
			fail("--headless needs --level N")
		}
		if !movesSet {
			fail("--headless needs --moves <moves>")
		}
		if err := RunHeadless(level, moves); err != nil {
			fail("%s", err)
		}
		return
	}
	if err := RunUI(level); err != nil { // level 0: open the level list
		fail("%s", err)
	}
}
