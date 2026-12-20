// Command qwenban is a terminal Sokoban game: 100 puzzles from DeepMind's
// Boxoban set, played with the keyboard, with undo, restart and hints; a
// solver (`qwenban solve`), own level files (`qwenban play FILE`) and kept
// progress. See README.md.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"qwenban/levels"
	"qwenban/progress"
	"qwenban/sokoban"
	"qwenban/solver"
	"qwenban/xsb"
)

// version is the game's version. The release workflow sets it from the git
// tag with -X main.version=${TAG#v}.
var version = "0.2.0"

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
	switch opts.cmd {
	case "solve":
		if err := solveCmd(opts.file); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
			os.Exit(1)
		}
		return
	case "play":
		src, err := openFile(opts.file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
			os.Exit(1)
		}
		if err := runUI(src, opts.store(), 0); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
			os.Exit(1)
		}
		return
	}
	if opts.headless {
		var err error
		if opts.file != "" {
			err = headlessFileRun(os.Stdout, opts.file, opts.level, opts.moves)
		} else {
			err = headlessRun(os.Stdout, opts.level, opts.moves)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
			os.Exit(1)
		}
		return
	}
	if err := runUI(nil, opts.store(), opts.level); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", program, err)
		os.Exit(1)
	}
}

// solveCmd solves the first level of a level file and prints the solution as
// one line of l u r d letters (upper case for pushes). No solution prints
// "no solution" and exits 1.
func solveCmd(file string) error {
	f, err := xsb.Parse(file)
	if err != nil {
		return err
	}
	sol, err := solver.Solve(f.Levels[0])
	if errors.Is(err, solver.ErrNoSolution) {
		fmt.Println("no solution")
		os.Exit(1)
	}
	if err != nil {
		return err
	}
	fmt.Println(sol.Moves)
	return nil
}

// openFile parses a level file into a UI source.
func openFile(path string) (*fileSrc, error) {
	f, err := xsb.Parse(path)
	if err != nil {
		return nil, err
	}
	return &fileSrc{path: path, levels: f.Levels}, nil
}

// options holds the parsed command line.
type options struct {
	cmd      string // "", "solve", "play"
	file     string // level file: subcommand argument or --file
	version  bool
	headless bool
	level    int // 1-based within the level set
	moves    string
	hasLevel bool
	hasMoves bool
}

// store opens the progress store for the command's level set: "builtin" for
// the built-in levels, the file path otherwise. Errors are nil-safe: the game
// plays on without progress.
func (o *options) store() *progress.Store {
	name := "builtin"
	if o.file != "" {
		name = o.file
	}
	s, err := progress.Open(name)
	if err != nil {
		return nil
	}
	return s
}

// parseArgs parses qwenban's command line: the subcommands `solve FILE` and
// `play FILE`, and the flags --level N, --version, --headless, --moves STR,
// --file F (each flag also as --flag=value). Anything else is an error.
func parseArgs(args []string) (*options, error) {
	o := &options{}
	if len(args) > 0 {
		switch args[0] {
		case "solve", "play":
			if len(args) != 2 || strings.HasPrefix(args[1], "--") {
				return nil, fmt.Errorf("usage: %s %s FILE", program, args[0])
			}
			o.cmd, o.file = args[0], args[1]
			return o, nil
		}
	}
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
		case "file":
			v := val
			if !hasVal {
				if i+1 >= len(args) {
					return nil, fmt.Errorf("--file needs a level file")
				}
				v = args[i+1]
				i++
			}
			o.file = v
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
	if o.file != "" && !o.headless {
		return nil, fmt.Errorf("--file needs --headless")
	}
	if o.hasLevel && o.file == "" && (o.level < 1 || o.level > 100) {
		return nil, fmt.Errorf("level %d out of range 1-100", o.level)
	}
	if o.headless && !o.hasLevel {
		return nil, fmt.Errorf("--headless needs --level N")
	}
	if o.hasMoves && !o.headless {
		return nil, fmt.Errorf("--moves needs --headless")
	}
	return o, nil
}

// headlessRun plays moves (Sokoban letters l u r d, either case) on built-in
// level n and writes the final board rows, then a last line "solved" or
// "not solved".
func headlessRun(w io.Writer, level int, moves string) error {
	rows, err := levels.Level(level)
	if err != nil {
		return err
	}
	return headlessRows(w, rows, moves)
}

// headlessFileRun replays moves on level n of a level file, exactly as
// headlessRun does for the built-in levels.
func headlessFileRun(w io.Writer, file string, level int, moves string) error {
	f, err := xsb.Parse(file)
	if err != nil {
		return err
	}
	if level < 1 || level > len(f.Levels) {
		return fmt.Errorf("level %d out of range 1-%d", level, len(f.Levels))
	}
	return headlessRows(w, f.Levels[level-1], moves)
}

// headlessRows plays moves on one level's rows and prints the result.
func headlessRows(w io.Writer, rows []string, moves string) error {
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
