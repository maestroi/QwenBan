package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

//go:embed VERSION
var versionFile string

func version() string { return strings.TrimSpace(versionFile) }

const usageHeadless = "usage: qwenban --headless (--level N | --file FILE) --moves S"

// run dispatches CLI args and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return runTUI(0, stderr)
	}
	switch args[0] {
	case "--version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "usage: qwenban --version")
			return 1
		}
		fmt.Fprintf(stdout, "qwenban %s\n", version())
		return 0
	case "--level":
		if len(args) != 2 {
			fmt.Fprintln(stderr, "usage: qwenban --level N")
			return 1
		}
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 1 || n > 100 {
			fmt.Fprintf(stderr, "invalid level %q: want 1-100\n", args[1])
			return 1
		}
		return runTUI(n, stderr)
	case "--headless":
		level, file, movesStr := -1, "", ""
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--level":
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, usageHeadless)
					return 1
				}
				n, err := strconv.Atoi(args[i+1])
				if err != nil || n < 1 || n > 100 {
					fmt.Fprintf(stderr, "invalid level %q: want 1-100\n", args[i+1])
					return 1
				}
				level = n
				i++
			case "--file":
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, usageHeadless)
					return 1
				}
				file = args[i+1]
				i++
			case "--moves":
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, usageHeadless)
					return 1
				}
				movesStr = args[i+1]
				i++
			default:
				fmt.Fprintf(stderr, "unknown flag: %s\n", args[i])
				return 1
			}
		}
		if (level < 1) == (file == "") {
			// exactly one of --level / --file is required
			fmt.Fprintln(stderr, usageHeadless)
			return 1
		}
		if movesStr == "" {
			fmt.Fprintln(stderr, usageHeadless)
			return 1
		}
		var err error
		if file != "" {
			err = RunHeadlessFile(file, movesStr)
		} else {
			err = RunHeadless(level, movesStr)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case "solve":
		if len(args) != 2 {
			fmt.Fprintln(stderr, "usage: qwenban solve FILE")
			return 1
		}
		if err := runSolve(args[1], stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case "play":
		if len(args) != 2 {
			fmt.Fprintln(stderr, "usage: qwenban play FILE")
			return 1
		}
		if _, err := ParseLevels(args[1]); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stderr, "%s: play is not implemented yet (level list arrives with M8)\n", args[1])
		return 1
	default:
		fmt.Fprintf(stderr, "unknown flag: %s\n", args[0])
		return 1
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// runTUI runs the terminal frontend; an error becomes one stderr line + exit 1.
func runTUI(startLevel int, stderr io.Writer) int {
	if err := RunTUI(startLevel); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
