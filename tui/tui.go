// Package tui draws the level list and the play screen and reads keys:
// raw mode, alternate screen, redraw in place. It restores the terminal
// exactly — cursor shown, screen as it was — before it returns.
package tui

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"qwenban/game"
	"qwenban/progress"
	"qwenban/solver"
)

// keyWindow is how long readKey waits for the rest of an escape
// sequence before treating a lone ESC as the Esc key.
const keyWindow = 30 * time.Millisecond

// Source is where the TUI plays levels from: the built-in puzzles or
// the levels of one file. Title names the list ("qwenban" or the file
// name), Key names the progress source.
type Source struct {
	Title  string
	Levels [][]string
	Key    string
}

// Run starts the game over src. startLevel 0 opens the level list;
// 1 to len(src.Levels) opens that level directly. It puts the terminal
// in raw mode on the alternate screen and restores it before returning.
func Run(src Source, startLevel int) error {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("terminal: %w", err)
	}
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print("\x1b[?25h\x1b[?1049l")
	defer term.Restore(fd, old)

	keys := make(chan byte, 256)
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				close(keys)
				return
			}
			for i := 0; i < n; i++ {
				keys <- buf[i]
			}
		}
	}()

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	sc := screen{src: src, store: progress.Open(), hintBox: -1}
	sc.list = startLevel < 1
	if !sc.list {
		if startLevel > len(src.Levels) {
			return fmt.Errorf("level %d out of range 1-%d", startLevel, len(src.Levels))
		}
		sc.st, err = loadLevel(src, startLevel)
		if err != nil {
			return err
		}
		sc.lvl = startLevel - 1
		sc.sel = sc.lvl
	}

	sc.draw()
	for {
		select {
		case <-winch:
			sc.draw()
		default:
		}
		switch k := readKey(keys); {
		case k == "":
			return nil // stdin closed
		case sc.list:
			switch k {
			case "up", "w", "left", "a":
				if sc.sel > 0 {
					sc.sel--
				}
			case "down", "s", "right", "d":
				if sc.sel < len(sc.src.Levels)-1 {
					sc.sel++
				}
			case "enter":
				lvl := sc.sel
				st, err := loadLevel(src, lvl+1)
				if err != nil {
					return err
				}
				sc.lvl, sc.st = lvl, st
				sc.clearHint()
				sc.list = false
			case "q", "esc":
				return nil
			}
		default:
			switch k {
			case "up", "w":
				sc.move(game.Up)
			case "down", "s":
				sc.move(game.Down)
			case "left", "a":
				sc.move(game.Left)
			case "right", "d":
				sc.move(game.Right)
			case "u":
				sc.st.Undo()
				sc.clearHint()
			case "r":
				sc.st.Reset()
				sc.clearHint()
			case "h":
				sc.hintNow()
			case "q":
				return nil
			case "esc":
				sc.list = true
				sc.sel = sc.lvl
				sc.clearHint()
			case "enter":
				if sc.st.Solved() {
					next, toList := advance(sc.lvl, len(sc.src.Levels))
					sc.lvl = next
					if toList {
						sc.list = true
						sc.sel = sc.lvl
						break
					}
					st, err := loadLevel(src, sc.lvl+1)
					if err != nil {
						return err
					}
					sc.st = st
					sc.clearHint()
				}
			}
		}
		sc.draw()
	}
}

// move steps the player, clears the hint (a real move supersedes it)
// and records the best result when the level turns solved.
func (sc *screen) move(d game.Dir) {
	was := sc.st.Solved()
	sc.st.Move(d)
	sc.clearHint()
	if !was && sc.st.Solved() {
		sc.store.Record(sc.src.Key, sc.lvl+1, sc.st.Moves(), sc.st.Pushes())
	}
}

// hintNow solves the current position with the program's own solver:
// the status line names the push that follows and the board marks the
// box it pushes; a position that cannot be solved any more says so.
func (sc *screen) hintNow() {
	sc.clearHint()
	if sc.st.Solved() {
		return
	}
	v := sc.st.View()
	steps, ok := solver.Solve(v)
	if !ok {
		sc.hint = "no solution from here: u undo, r restart"
		return
	}
	for _, s := range steps {
		if s.Push {
			sc.hintBox = s.Box
			sc.hint = fmt.Sprintf("hint: push the box at row %d, column %d %s", s.Box/v.W+1, s.Box%v.W+1, dirWord(s.Dir))
			return
		}
	}
}

func (sc *screen) clearHint() {
	sc.hint, sc.hintBox = "", -1
}

// dirWord names a direction the way the hint line does.
func dirWord(d game.Dir) string {
	switch d {
	case game.Up:
		return "up"
	case game.Down:
		return "down"
	case game.Left:
		return "left"
	case game.Right:
		return "right"
	}
	return "?"
}

// screen is what the TUI shows: the source and its progress store, and
// the current view of the game.
type screen struct {
	src     Source
	store   *progress.Store
	list    bool
	sel     int
	lvl     int
	st      game.State
	hint    string
	hintBox int
}

// advance returns the next level to play after solving level lvl
// (0-based, count levels in all); toList reports that the level list
// should open instead, after the last level.
func advance(lvl, count int) (next int, toList bool) {
	if lvl+1 >= count {
		return lvl, true
	}
	return lvl + 1, false
}

// loadLevel parses level n (1-based) of src into a fresh state.
func loadLevel(src Source, n int) (game.State, error) {
	if n < 1 || n > len(src.Levels) {
		return game.State{}, fmt.Errorf("level %d out of range 1-%d", n, len(src.Levels))
	}
	return game.NewState(src.Levels[n-1])
}

// draw renders the whole screen in place: the level list, or the board
// with its status and hint lines. Raw mode clears OPOST, so every line
// ends with CRLF.
func (sc *screen) draw() {
	_, h := size()
	var b strings.Builder
	b.WriteString("\x1b[2J\x1b[H")
	count := len(sc.src.Levels)
	if sc.list {
		fmt.Fprintf(&b, "%s - level list\r\n", sc.src.Title)
		b.WriteString("arrows/WASD move  Enter play  q quit\r\n")
		viewport := h - 3
		if viewport < 1 {
			viewport = 1
		}
		if viewport > count {
			viewport = count
		}
		start := sc.sel - viewport/2
		if start < 0 {
			start = 0
		}
		if start+viewport > count {
			start = count - viewport
		}
		for i := start; i < start+viewport; i++ {
			mark := ""
			if best, ok := sc.store.Best(sc.src.Key, i+1); ok {
				mark = fmt.Sprintf(" ✓ best %d moves", best.Moves)
			}
			if i == sc.sel {
				fmt.Fprintf(&b, "\x1b[7m %3d \x1b[0m%s\r\n", i+1, mark)
			} else {
				fmt.Fprintf(&b, " %3d %s\r\n", i+1, mark)
			}
		}
	} else {
		rows := sc.st.Render()
		hr, hc := -1, -1
		if sc.hintBox >= 0 {
			w := len(rows[0])
			hr, hc = sc.hintBox/w, sc.hintBox%w
		}
		for r, row := range rows {
			if r == hr {
				b.WriteString(row[:hc])
				b.WriteString("B")
				b.WriteString(row[hc+1:])
			} else {
				b.WriteString(row)
			}
			b.WriteString("\r\n")
		}
		b.WriteString("\r\n")
		if sc.st.Solved() {
			fmt.Fprintf(&b, "Solved in %d moves, %d pushes. Enter: next level\r\n", sc.st.Moves(), sc.st.Pushes())
		} else if sc.hint != "" {
			b.WriteString(sc.hint)
			b.WriteString("\r\n")
		} else {
			fmt.Fprintf(&b, "Level %d/%d  moves %d  pushes %d\r\n", sc.lvl+1, count, sc.st.Moves(), sc.st.Pushes())
		}
		b.WriteString("arrows/WASD move  u undo  r restart  Esc list  q quit\r\n")
	}
	fmt.Print(b.String())
}

// size returns the terminal size, falling back to 80x24.
func size() (int, int) {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w < 1 || h < 1 {
		return 80, 24
	}
	return w, h
}

// readKey reads one key press: Enter, Esc, an arrow-key name, or the
// typed character. It returns "" when stdin is closed.
func readKey(keys <-chan byte) string {
	var b byte
	var ok bool
	select {
	case b, ok = <-keys:
		if !ok {
			return ""
		}
	}
	switch b {
	case '\r', '\n':
		return "enter"
	case 0x1b:
		b2, ok := nextByte(keys)
		if !ok || (b2 != '[' && b2 != 'O') {
			return "esc"
		}
		b3, ok := nextByte(keys)
		if !ok {
			return "esc"
		}
		switch b3 {
		case 'A':
			return "up"
		case 'B':
			return "down"
		case 'C':
			return "right"
		case 'D':
			return "left"
		}
		return "esc"
	default:
		return string(rune(b))
	}
}

// nextByte waits briefly for the next byte of an escape sequence.
func nextByte(keys <-chan byte) (byte, bool) {
	timer := time.NewTimer(keyWindow)
	defer timer.Stop()
	select {
	case b, ok := <-keys:
		return b, ok
	case <-timer.C:
		return 0, false
	}
}
