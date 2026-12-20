// Command qwenban is a terminal Sokoban game: 100 puzzles from DeepMind's
// Boxoban set, played with the keyboard, with undo and restart. See README.md.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"qwenban/levels"
	"qwenban/sokoban"
)

// version is the game's version. The release workflow sets it from the git
// tag with -X main.version=${TAG#v}.
var version = "0.1.0"

const program = "qwenban"

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
		os.Exit(1)
	}
	if opts.version {
		fmt.Printf("%s %s\n", program, version)
		return
	}
	if opts.headless {
		if err := headlessRun(os.Stdout, opts.level, opts.moves); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
			os.Exit(1)
		}
		return
	}
	if err := runUI(opts.level); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
		os.Exit(1)
	}
}

// options holds the parsed command line.
type options struct {
	version  bool
	headless bool
	level    int // 1..100 when levelSet
	moves    string
	hasLevel bool
	hasMoves bool
}

// parseArgs parses qwenban's flags: --level N, --version, --headless,
// --moves STR (each also as --flag=value). Anything else is an error.
func parseArgs(args []string) (*options, error) {
	o := &options{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			return nil, fmt.Errorf("unexpected argument %q", a)
		}
		name, val := a[2:], ""
		hasVal := false
		if j := strings.IndexByte(name, '='); j >= 0 {
			name, val, hasVal = name[:j], name[j+1:], true
		}
		switch name {
		case "version":
			o.version = true
		case "headless":
			o.headless = true
		case "level":
			v := val
			if !hasVal {
				if i+1 >= len(args) {
					return nil, fmt.Errorf("--level needs a number")
				}
				v = args[i+1]
				i++
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("invalid level %q", v)
			}
			o.level, o.hasLevel = n, true
		case "moves":
			v := val
			if !hasVal {
				if i+1 >= len(args) {
					return nil, fmt.Errorf("--moves needs letters l u r d")
				}
				v = args[i+1]
				i++
			}
			o.moves, o.hasMoves = v, true
		default:
			return nil, fmt.Errorf("unknown flag --%s", name)
		}
	}
	if o.version {
		return o, nil
	}
	if o.hasLevel && (o.level < 1 || o.level > 100) {
		return nil, fmt.Errorf("level %d out of range 1-100", o.level)
	}
	if o.headless && !o.hasLevel {
		return nil, fmt.Errorf("--headless needs --level N (1-100)")
	}
	if o.hasMoves && !o.headless {
		return nil, fmt.Errorf("--moves needs --headless")
	}
	return o, nil
}

// headlessRun plays moves (Sokoban letters l u r d, either case) on level n
// and writes the final board rows, then a last line "solved" or "not solved".
func headlessRun(w io.Writer, level int, moves string) error {
	rows, err := levels.Level(level)
	if err != nil {
		return err
	}
	board, err := sokoban.New(rows)
	if err != nil {
		return err
	}
	ms, err := sokoban.ParseMoves(moves)
	if err != nil {
		return err
	}
	for _, m := range ms {
		board.Move(m) // blocked moves do nothing, as in the game
	}
	for _, row := range board.Rows() {
		fmt.Fprintln(w, row)
	}
	if board.Solved() {
		fmt.Fprintln(w, "solved")
	} else {
		fmt.Fprintln(w, "not solved")
	}
	return nil
}
