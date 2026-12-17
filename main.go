// Command qwenban is a Sokoban game in the terminal: 100 puzzles from
// DeepMind's Boxoban set, played with the keyboard, with undo and
// restart, from the first puzzle to the last.
package main

import (
	"fmt"
	"os"
	"strconv"

	"qwenban/game"
	"qwenban/levels"
	"qwenban/tui"
)

// version is the game's version. The release build overrides it with
// -ldflags "-X main.version=<tag>" so --version prints the tag's version.
var version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "qwenban:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	level, hasLevel := 0, false
	headless := false
	moves, hasMoves := "", false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version":
			fmt.Printf("qwenban %s\n", version)
			return nil
		case "--headless":
			headless = true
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
		default:
			return fmt.Errorf("unknown flag %q", args[i])
		}
	}
	if headless {
		if !hasLevel {
			return fmt.Errorf("--headless needs --level N")
		}
		if !hasMoves {
			return fmt.Errorf("--headless needs --moves")
		}
		if level < 1 || level > levels.Count {
			return fmt.Errorf("level %d out of range 1-%d", level, levels.Count)
		}
		return headlessPlay(level, moves)
	}
	if hasMoves {
		return fmt.Errorf("--moves needs --headless")
	}
	if hasLevel && (level < 1 || level > levels.Count) {
		return fmt.Errorf("level %d out of range 1-%d", level, levels.Count)
	}
	return tui.Run(level) // 0 (no --level) opens the level list
}

// headlessPlay applies the move letters on level n, prints the final
// board with the standard Sokoban characters and ends with solved or
// not solved. A letter that is not a move is an error.
func headlessPlay(n int, moves string) error {
	lv, err := levels.Get(n)
	if err != nil {
		return err
	}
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
