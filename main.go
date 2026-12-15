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

// run dispatches CLI args and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: qwenban [--version | --level N]")
		return 1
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
		fmt.Fprintln(stderr, "level playback is not implemented yet")
		return 1
	case "--headless":
		fmt.Fprintln(stderr, "headless play is not implemented yet")
		return 1
	default:
		fmt.Fprintf(stderr, "unknown flag: %s\n", args[0])
		return 1
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
