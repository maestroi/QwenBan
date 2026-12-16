package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// version is the game's version; GOAL.md ends this goal at 0.2.0 and the
// v0.2.0 tag's --version must print it.
const version = "0.2.0"

// run parses the command line and returns the process exit code.
// Every bad input path prints one line on stderr and exits 1, never a panic.
func run(args []string) int {
	var (
		level    int
		levelSet bool
		headless bool
		moves    string
		movesSet bool
		showVer  bool
		command  string // "solve" or "play"
		file     string
	)
	for i := 0; i < len(args); i++ {
		a := args[i]
		value := func(name string) (string, bool) {
			if i+1 >= len(args) {
				fmt.Fprintf(os.Stderr, "qwenban: %s needs a value\n", name)
				return "", false
			}
			i++
			return args[i], true
		}
		switch {
		case a == "--version":
			showVer = true
		case a == "--headless":
			headless = true
		case strings.HasPrefix(a, "--level="):
			levelStr := strings.TrimPrefix(a, "--level=")
			n, err := strconv.Atoi(levelStr)
			if err != nil {
				fmt.Fprintf(os.Stderr, "qwenban: --level wants a number, got %q\n", levelStr)
				return 1
			}
			level, levelSet = n, true
		case a == "--level":
			v, ok := value("--level")
			if !ok {
				return 1
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				fmt.Fprintf(os.Stderr, "qwenban: --level wants a number, got %q\n", v)
				return 1
			}
			level, levelSet = n, true
		case strings.HasPrefix(a, "--moves="):
			moves = strings.TrimPrefix(a, "--moves=")
			movesSet = true
		case a == "--moves":
			v, ok := value("--moves")
			if !ok {
				return 1
			}
			moves, movesSet = v, true
		case a == "solve" || a == "play":
			if command != "" {
				fmt.Fprintf(os.Stderr, "qwenban: %s and %s cannot combine\n", command, a)
				return 1
			}
			if i+1 >= len(args) {
				fmt.Fprintf(os.Stderr, "qwenban: %s needs a level file\n", a)
				return 1
			}
			i++
			command, file = a, args[i]
		default:
			fmt.Fprintf(os.Stderr, "qwenban: unknown flag %q\n", a)
			return 1
		}
	}
	if showVer {
		fmt.Printf("qwenban %s\n", version)
		return 0
	}
	if headless {
		if !levelSet {
			fmt.Fprintln(os.Stderr, "qwenban: --headless needs --level N")
			return 1
		}
		if level < 1 || level > 100 {
			fmt.Fprintf(os.Stderr, "qwenban: level %d out of range (want 1-100)\n", level)
			return 1
		}
		if !movesSet {
			fmt.Fprintln(os.Stderr, "qwenban: --headless needs --moves <moves>")
			return 1
		}
		code, err := runHeadless(level, moves)
		if err != nil {
			fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
			return 1
		}
		return code
	}
	if movesSet {
		fmt.Fprintln(os.Stderr, "qwenban: --moves needs --headless")
		return 1
	}
	if levelSet && (level < 1 || level > 100) {
		fmt.Fprintf(os.Stderr, "qwenban: level %d out of range (want 1-100)\n", level)
		return 1
	}
	if command == "solve" {
		levels, err := ParseLevelFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
			return 1
		}
		sol, _, ok := Solve(levels[0])
		if !ok {
			fmt.Fprintln(os.Stdout, "no solution")
			return 1
		}
		fmt.Fprintln(os.Stdout, sol)
		return 0
	}
	if command == "play" {
		levels, err := ParseLevelFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
			return 1
		}
		if !isTerminal(os.Stdin) {
			fmt.Fprintln(os.Stderr, "qwenban: the game needs a terminal")
			return 1
		}
		return runTUIFile(file, levels)
	}
	if !isTerminal(os.Stdin) {
		fmt.Fprintln(os.Stderr, "qwenban: the game needs a terminal")
		return 1
	}
	return runTUI(levelSet, level)
}

func main() {
	os.Exit(run(os.Args[1:]))
}
