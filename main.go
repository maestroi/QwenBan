// Command qwenban is a terminal Sokoban game with 100 built-in Boxoban
// levels.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"qwenban/internal/game"
	"qwenban/internal/levels"
	"qwenban/internal/tui"
)

// version is the game version; release builds override it with
// -ldflags "-X main.version=<tag>".
var version = "0.1.0"

const totalLevels = 100

type options struct {
	headless bool
	version  bool
	level    int
	hasLevel bool
	moves    string
	hasMoves bool
}

func parseArgs(args []string) (options, error) {
	var o options
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--headless":
			o.headless = true
		case arg == "--version":
			o.version = true
		case arg == "--level" || strings.HasPrefix(arg, "--level="):
			val, ok := strings.CutPrefix(arg, "--level=")
			if !ok {
				if i+1 >= len(args) {
					return o, fmt.Errorf("flag --level needs a value")
				}
				i++
				val = args[i]
			}
			n, err := strconv.Atoi(val)
			if err != nil {
				return o, fmt.Errorf("invalid level %q: must be a number from 1 to %d", val, totalLevels)
			}
			if n < 1 || n > totalLevels {
				return o, fmt.Errorf("level %d out of range: must be 1 to %d", n, totalLevels)
			}
			o.level, o.hasLevel = n, true
		case arg == "--moves" || strings.HasPrefix(arg, "--moves="):
			val, ok := strings.CutPrefix(arg, "--moves=")
			if !ok {
				if i+1 >= len(args) {
					return o, fmt.Errorf("flag --moves needs a value")
				}
				i++
				val = args[i]
			}
			o.moves, o.hasMoves = val, true
		case strings.HasPrefix(arg, "-") && arg != "-":
			return o, fmt.Errorf("unknown flag %q", arg)
		default:
			return o, fmt.Errorf("unexpected argument %q", arg)
		}
	}
	return o, nil
}

func validMoves(moves string) error {
	for i := 0; i < len(moves); i++ {
		switch moves[i] {
		case 'l', 'u', 'r', 'd', 'L', 'U', 'R', 'D':
		default:
			return fmt.Errorf("invalid move %q: moves are l, u, r or d", string(moves[i]))
		}
	}
	return nil
}

func headless(level int, moves string, out io.Writer) error {
	if err := validMoves(moves); err != nil {
		return err
	}
	lvl, err := levels.Get(level)
	if err != nil {
		return err
	}
	st := game.New(lvl)
	for i := 0; i < len(moves); i++ {
		if _, err := st.Move(moves[i]); err != nil {
			return err
		}
	}
	rows := st.Rows()
	for r := 0; r < len(rows); r++ {
		if _, err := fmt.Fprintln(out, rows[r]); err != nil {
			return err
		}
	}
	if st.Solved() {
		_, err = fmt.Fprintln(out, "solved")
	} else {
		_, err = fmt.Fprintln(out, "not solved")
	}
	return err
}

func run(args []string, in *os.File, stdout *os.File, stderr io.Writer) int {
	o, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "qwenban: "+err.Error())
		return 1
	}
	if o.version {
		fmt.Fprintln(stdout, "qwenban "+version)
		return 0
	}
	if o.headless {
		level := 1
		if o.hasLevel {
			level = o.level
		}
		if err := headless(level, o.moves, stdout); err != nil {
			fmt.Fprintln(stderr, "qwenban: "+err.Error())
			return 1
		}
		return 0
	}
	if o.hasMoves {
		fmt.Fprintln(stderr, "qwenban: --moves requires --headless")
		return 1
	}
	start := 0
	if o.hasLevel {
		start = o.level
	}
	if err := tui.Run(start, in, stdout); err != nil {
		fmt.Fprintln(stderr, "qwenban: "+err.Error())
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
