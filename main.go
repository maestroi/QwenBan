package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// version is the release version; the v0.2.0 tag builds this exact string.
const version = "0.2.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main in a testable form: it returns the exit code and writes all
// output to the given writers. Errors are always one line on stderr.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "solve" || args[0] == "play") {
		return runSubcommand(args[0], args[1:], stdout, stderr)
	}
	fs := flag.NewFlagSet("qwenban", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors are reported by us, one line only
	level := fs.Int("level", 0, "start level N (1-100) directly")
	headless := fs.Bool("headless", false, "play moves on a level and print the result")
	moves := fs.String("moves", "", "moves to play in headless mode (letters l u r d, upper case = push)")
	file := fs.String("file", "", "level file to play from (with --headless)")
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, "qwenban:", err)
		return 1
	}
	if *showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}
	levelSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "level" {
			levelSet = true
		}
	})
	if *file != "" {
		if !*headless {
			fmt.Fprintln(stderr, "qwenban: --file needs --headless")
			return 1
		}
		levels, err := ParseLevelFile(*file)
		if err != nil {
			fmt.Fprintln(stderr, "qwenban:", err)
			return 1
		}
		if !levelSet {
			fmt.Fprintf(stderr, "qwenban: --headless needs --level 1-%d\n", len(levels))
			return 1
		}
		if *level < 1 || *level > len(levels) {
			fmt.Fprintf(stderr, "qwenban: level %d out of range 1-%d in %s\n", *level, len(levels), *file)
			return 1
		}
		out, code := runHeadlessRows(levels[*level-1], *moves)
		fmt.Fprint(stdout, out)
		return code
	}
	if levelSet && (*level < 1 || *level > 100) {
		fmt.Fprintf(stderr, "qwenban: level %d out of range 1-100\n", *level)
		return 1
	}
	if *headless {
		if !levelSet {
			fmt.Fprintln(stderr, "qwenban: --headless needs --level 1-100")
			return 1
		}
		out, code := RunHeadless(*level, *moves)
		fmt.Fprint(stdout, out)
		return code
	}
	start := 0
	if levelSet {
		start = *level
	}
	if err := RunUI(start); err != nil {
		fmt.Fprintln(stderr, "qwenban:", err)
		return 1
	}
	return 0
}

// runSubcommand handles "qwenban solve FILE" and "qwenban play FILE".
func runSubcommand(cmd string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("qwenban "+cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, "qwenban:", err)
		return 1
	}
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintf(stderr, "qwenban: %s needs exactly one level file\n", cmd)
		return 1
	}
	path := rest[0]
	levels, err := ParseLevelFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "qwenban:", err)
		return 1
	}
	if cmd == "solve" {
		// solve reads the first level of the file.
		board, err := NewBoard(levels[0])
		if err != nil {
			fmt.Fprintf(stderr, "qwenban: %s: level 1: %v\n", path, err)
			return 1
		}
		sol, _, ok := SolveBoard(board)
		if !ok {
			fmt.Fprintln(stdout, "no solution")
			return 1
		}
		fmt.Fprintln(stdout, sol)
		return 0
	}
	if err := RunUIFile(levels, path); err != nil {
		fmt.Fprintln(stderr, "qwenban:", err)
		return 1
	}
	return 0
}
