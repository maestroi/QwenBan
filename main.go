// Command qwenban is a Sokoban game in the terminal: 100 puzzles from
// DeepMind's Boxoban set, played with the keyboard, with undo, restart
// and hints, a solver for standard level files, your own level files
// and progress kept between sessions.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"qwenban/game"
	"qwenban/levels"
	"qwenban/progress"
	"qwenban/sokfile"
	"qwenban/solver"
	"qwenban/tui"
)

// version is the game's version. The release build overrides it with
// -ldflags "-X main.version=<tag>" so --version prints the tag's version.
var version = "0.2.0"

// errNoSolution is returned when the solver found no solution: the
// message went to stdout, so main prints nothing more.
var errNoSolution = errors.New("no solution")

func main() {
	if err := run(os.Args[1:]); err != nil {
		if !errors.Is(err, errNoSolution) {
			fmt.Fprintln(os.Stderr, "qwenban:", err)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	level, hasLevel := 0, false
	headless := false
	moves, hasMoves := "", false
	file := ""
	command := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			fmt.Printf("qwenban %s\n", version)
			return nil
		case "--headless":
			headless = true
		case "--file":
			if i+1 >= len(args) {
				return fmt.Errorf("--file needs a level file")
			}
			i++
			if file != "" {
				return fmt.Errorf("only one level file")
			}
			file = args[i]
		case "--level":
			if i+1 >= len(args) {
				return fmt.Errorf("--level needs a number")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("bad level %q", args[i])
			}
			level, hasLevel = n, true
		case "--moves":
			if i+1 >= len(args) {
				return fmt.Errorf("--moves needs l/u/r/d letters")
			}
			i++
			moves, hasMoves = args[i], true
		case "solve", "play":
			if command != "" {
				return fmt.Errorf("only one command at a time")
			}
			if i+1 >= len(args) {
				return fmt.Errorf("%s needs a level file", args[i])
			}
			if file != "" {
				return fmt.Errorf("only one level file")
			}
			command = args[i]
			i++
			file = args[i]
		default:
			return fmt.Errorf("unknown flag %q", args[i])
		}
	}
	switch command {
	case "solve":
		return solveCmd(file)
	case "play":
		return playCmd(file, level, hasLevel)
	}
	if file != "" && !headless {
		return fmt.Errorf("--file needs --headless")
	}
	if headless {
		if !hasLevel {
			return fmt.Errorf("--headless needs --level N")
		}
		if !hasMoves {
			return fmt.Errorf("--headless needs --moves")
		}
		var lv game.Level
		var err error
		if file != "" {
			lv, err = fileLevel(file, level)
		} else {
			if level < 1 || level > levels.Count {
				return fmt.Errorf("level %d out of range 1-%d", level, levels.Count)
			}
			lv, err = levels.Get(level)
		}
		if err != nil {
			return err
		}
		return playMoves(lv, moves)
	}
	if hasMoves {
		return fmt.Errorf("--moves needs --headless")
	}
	if hasLevel && (level < 1 || level > levels.Count) {
		return fmt.Errorf("level %d out of range 1-%d", level, levels.Count)
	}
	return tui.Run(level) // 0 (no --level) opens the level list
}

// solveCmd solves the first level of a standard Sokoban file and prints
// the solution as one line of l/u/r/d letters, upper case for pushes.
func solveCmd(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lv, err := sokfile.ParseFirst(string(data))
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	sol, ok := solver.Solve(lv)
	if !ok {
		fmt.Println("no solution")
		return errNoSolution
	}
	fmt.Println(sol)
	return nil
}

// playCmd opens the level list for the levels of one file.
func playCmd(file string, startLevel int, hasLevel bool) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lvs, err := sokfile.Parse(string(data))
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	title := fmt.Sprintf("qwenban — %s levels 1-%d", filepath.Base(file), len(lvs))
	prog := openFileProgress(file)
	start := 0
	if hasLevel {
		start = startLevel
	}
	return tui.RunFile(lvs, title, prog, start)
}

// openFileProgress opens the progress store of a level file; when it
// cannot be opened the game still plays, without marks.
func openFileProgress(file string) *progress.Store {
	key, err := progress.KeyForFile(file)
	if err != nil {
		return nil
	}
	prog, err := progress.Open(key)
	if err != nil {
		return nil
	}
	return prog
}

// fileLevel returns level n (1-based) of a standard Sokoban file.
func fileLevel(file string, n int) (game.Level, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return game.Level{}, err
	}
	lvs, err := sokfile.Parse(string(data))
	if err != nil {
		return game.Level{}, fmt.Errorf("%s: %w", file, err)
	}
	if n < 1 || n > len(lvs) {
		return game.Level{}, fmt.Errorf("level %d out of range 1-%d", n, len(lvs))
	}
	return lvs[n-1], nil
}

// playMoves applies the move letters on lv, prints the final board with
// the standard Sokoban characters and ends with solved or not solved.
// A letter that is not a move is an error.
func playMoves(lv game.Level, moves string) error {
	st := game.NewState(lv)
	for i := 0; i < len(moves); i++ {
		d, ok := game.DirFromLetter(moves[i])
		if !ok {
			return fmt.Errorf("bad move letter %q", string(moves[i]))
		}
		st.Move(d) // a blocked move does nothing, as in the game
	}
	for _, r := range st.Rows() {
		fmt.Println(r)
	}
	if st.Solved() {
		fmt.Println("solved")
	} else {
		fmt.Println("not solved")
	}
	return nil
}
