// qwenban is a Sokoban game for the terminal: the first 100 puzzles of
// DeepMind's Boxoban set, played over SSH with the keyboard.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"qwenban/internal/game"
	"qwenban/internal/levels"
)

// version is the program version; the v* release tag matches it.
const version = "0.1.0"

type options struct {
	level    int // 0 = not given
	levelSet bool
	headless bool
	moves    string
	movesSet bool
	version  bool
}

// parseFlags reads --level N, --headless, --moves STR and --version.
// Unknown flags and bad values are errors, reported on one line.
func parseFlags(args []string) (options, error) {
	var o options
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, value, hasValue := strings.Cut(a, "=")
		switch name {
		case "--version":
			o.version = true
		case "--headless":
			o.headless = true
		case "--level":
			if !hasValue {
				if i+1 >= len(args) {
					return o, errors.New("--level needs a number")
				}
				i++
				value = args[i]
			}
			n, err := strconv.Atoi(value)
			if err != nil {
				return o, fmt.Errorf("invalid level %q", value)
			}
			o.level = n
			o.levelSet = true
		case "--moves":
			if !hasValue {
				if i+1 >= len(args) {
					return o, errors.New("--moves needs letters")
				}
				i++
				value = args[i]
			}
			o.moves, o.movesSet = value, true
		default:
			return o, fmt.Errorf("unknown flag %s", a)
		}
	}
	if o.movesSet && !o.headless {
		return o, errors.New("--moves needs --headless")
	}
	if o.levelSet && (o.level < 1 || o.level > levels.Count()) {
		return o, fmt.Errorf("level %d out of range (1-%d)", o.level, levels.Count())
	}
	if o.headless {
		if o.level == 0 {
			return o, errors.New("--headless needs --level")
		}
		if !o.movesSet {
			return o, errors.New("--headless needs --moves")
		}
	}
	return o, nil
}

func main() {
	o, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
		os.Exit(1)
	}
	if o.version {
		fmt.Printf("qwenban %s\n", version)
		return
	}
	if o.headless {
		if err := runHeadless(o); err != nil {
			fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if err := runTUI(o.level); err != nil {
		fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
		os.Exit(1)
	}
}

// runHeadless plays o.moves on level o.level and prints the final board
// and, as the last line, solved or not solved.
func runHeadless(o options) error {
	rows, err := levels.Level(o.level)
	if err != nil {
		return err
	}
	st := game.New(rows)
	for _, ch := range o.moves {
		dir, ok := moveDir(ch)
		if !ok {
			return fmt.Errorf("invalid move %q (want l u r d)", string(ch))
		}
		st.Move(dir) // blocked moves do nothing, as in the game
	}
	for _, row := range st.Render() {
		fmt.Println(row)
	}
	if st.Solved() {
		fmt.Println("solved")
	} else {
		fmt.Println("not solved")
	}
	return nil
}

// moveDir maps a Sokoban solution letter (either case; upper case marks
// a push, the game works pushes out itself) to a direction.
func moveDir(ch rune) (game.Dir, bool) {
	switch strings.ToLower(string(ch)) {
	case "l":
		return game.Left, true
	case "u":
		return game.Up, true
	case "r":
		return game.Right, true
	case "d":
		return game.Down, true
	}
	return 0, false
}
