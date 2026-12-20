package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/openloop/qwenban/internal/game"
	"github.com/openloop/qwenban/internal/levels"
	"github.com/openloop/qwenban/internal/tui"
)

// version is set at release time via -ldflags "-X main.version=vX.Y.Z";
// the default is the current release version.
var version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("qwenban", flag.ContinueOnError)
	var (
		level    int
		headless bool
		moves    string
		showVer  bool
	)
	fs.IntVar(&level, "level", 0, "start level N (1-100)")
	fs.BoolVar(&headless, "headless", false, "play moves without a terminal")
	fs.StringVar(&moves, "moves", "", "moves to play in headless mode (l u r d)")
	fs.BoolVar(&showVer, "version", false, "print version and exit")
	// Capture flag errors so they become a single line, not usage text.
	var flagErr bytes.Buffer
	fs.SetOutput(&flagErr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, flagErr.String())
			return 0
		}
		msg := strings.TrimSpace(flagErr.String())
		if msg == "" {
			msg = err.Error()
		}
		// First line only.
		if idx := strings.IndexByte(msg, '\n'); idx >= 0 {
			msg = msg[:idx]
		}
		fmt.Fprintf(stderr, "qwenban: %s\n", msg)
		return 1
	}
	levelSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "level" {
			levelSet = true
		}
	})
	if showVer {
		fmt.Fprintf(stdout, "qwenban %s\n", version)
		return 0
	}
	if headless {
		return runHeadless(level, moves, stdout, stderr)
	}
	if levelSet {
		if err := validateLevel(level); err != nil {
			fmt.Fprintf(stderr, "qwenban: %v\n", err)
			return 1
		}
	}
	if err := tui.Run(level, loadGame); err != nil {
		fmt.Fprintf(stderr, "qwenban: %v\n", err)
		return 1
	}
	return 0
}

func validateLevel(n int) error {
	if n < 1 || n > 100 {
		return fmt.Errorf("level %d out of range 1-100", n)
	}
	return nil
}

func loadGame(n int) (*game.Game, error) {
	rows, err := levels.Load(n)
	if err != nil {
		return nil, err
	}
	return game.Parse(rows)
}

func runHeadless(level int, moves string, stdout, stderr io.Writer) int {
	if level == 0 {
		fmt.Fprintln(stderr, "qwenban: --headless requires --level N")
		return 1
	}
	if err := validateLevel(level); err != nil {
		fmt.Fprintf(stderr, "qwenban: %v\n", err)
		return 1
	}
	// Validate every move letter before playing anything, so a bad
	// letter is a one-line error with no board printed.
	dirs := make([]game.Dir, 0, len(moves))
	for _, r := range moves {
		switch strings.ToLower(string(r)) {
		case "l":
			dirs = append(dirs, game.Left)
		case "u":
			dirs = append(dirs, game.Up)
		case "r":
			dirs = append(dirs, game.Right)
		case "d":
			dirs = append(dirs, game.Down)
		default:
			fmt.Fprintf(stderr, "qwenban: invalid move %q\n", r)
			return 1
		}
	}
	g, err := loadGame(level)
	if err != nil {
		fmt.Fprintf(stderr, "qwenban: %v\n", err)
		return 1
	}
	for _, d := range dirs {
		// Blocked moves do nothing, as in the game; case (push
		// marking) is ignored — pushes are worked out by the game.
		g.Move(d)
	}
	for _, row := range g.Rows() {
		fmt.Fprintln(stdout, row)
	}
	if g.Solved() {
		fmt.Fprintln(stdout, "solved")
	} else {
		fmt.Fprintln(stdout, "not solved")
	}
	return 0
}
