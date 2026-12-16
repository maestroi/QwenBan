package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// version is the release version; the v0.1.0 tag builds this exact string.
const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main in a testable form: it returns the exit code and writes all
// output to the given writers. Errors are always one line on stderr.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("qwenban", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors are reported by us, one line only
	level := fs.Int("level", 0, "start level N (1-100) directly")
	headless := fs.Bool("headless", false, "play moves on a level and print the result")
	moves := fs.String("moves", "", "moves to play in headless mode (letters l u r d, upper case = push)")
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
