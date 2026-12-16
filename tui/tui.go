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
	"qwenban/levels"
)

// keyWindow is how long readKey waits for the rest of an escape
// sequence before treating a lone ESC as the Esc key.
const keyWindow = 30 * time.Millisecond

// Run starts the game. startLevel 0 opens the level list; 1 to 100
// opens that level directly. It puts the terminal in raw mode on the
// alternate screen and restores it before returning.
func Run(startLevel int) error {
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

	list := startLevel < 1
	lvl := 0
	var st game.State
	if !list {
		lvl = startLevel - 1
		rows, err := levels.Level(startLevel)
		if err != nil {
			return err
		}
		st, err = game.NewState(rows)
		if err != nil {
			return err
		}
	}
	sel := lvl

	draw(list, sel, lvl, st)
	for {
		select {
		case <-winch:
			draw(list, sel, lvl, st)
		default:
		}
		switch k := readKey(keys); {
		case k == "":
			return nil // stdin closed
		case list:
			switch k {
			case "up", "w", "left", "a":
				if sel > 0 {
					sel--
				}
			case "down", "s", "right", "d":
				if sel < levels.Count-1 {
					sel++
				}
			case "enter":
				lvl = sel
				var err error
				st, err = loadLevel(lvl + 1)
				if err != nil {
					return err
				}
				list = false
			case "q", "esc":
				return nil
			}
		default:
			switch k {
			case "up", "w":
				st.Move(game.Up)
			case "down", "s":
				st.Move(game.Down)
			case "left", "a":
				st.Move(game.Left)
			case "right", "d":
				st.Move(game.Right)
			case "u":
				st.Undo()
			case "r":
				st.Reset()
			case "q":
				return nil
			case "esc":
				list = true
				sel = lvl
			case "enter":
				if st.Solved() {
					next, toList := advance(lvl)
					lvl = next
					if toList {
						list = true
						sel = lvl
						break
					}
					var err error
					st, err = loadLevel(lvl + 1)
					if err != nil {
						return err
					}
				}
			}
		}
		draw(list, sel, lvl, st)
	}
}

// advance returns the next level to play after solving level lvl
// (0-based); toList reports that the level list should open instead,
// after the last level.
func advance(lvl int) (next int, toList bool) {
	if lvl+1 >= levels.Count {
		return lvl, true
	}
	return lvl + 1, false
}

// loadLevel parses level n (1-based) into a fresh state.
func loadLevel(n int) (game.State, error) {
	rows, err := levels.Level(n)
	if err != nil {
		return game.State{}, err
	}
	return game.NewState(rows)
}

// draw renders the whole screen in place: the level list, or the board
// with its status and hint lines. Raw mode clears OPOST, so every line
// ends with CRLF.
func draw(list bool, sel, lvl int, st game.State) {
	_, h := size()
	var b strings.Builder
	b.WriteString("\x1b[2J\x1b[H")
	if list {
		b.WriteString("qwenban - level list\r\n")
		b.WriteString("arrows/WASD move  Enter play  q quit\r\n")
		viewport := h - 3
		if viewport < 1 {
			viewport = 1
		}
		if viewport > levels.Count {
			viewport = levels.Count
		}
		start := sel - viewport/2
		if start < 0 {
			start = 0
		}
		if start+viewport > levels.Count {
			start = levels.Count - viewport
		}
		for i := start; i < start+viewport; i++ {
			if i == sel {
				fmt.Fprintf(&b, "\x1b[7m %3d \x1b[0m\r\n", i+1)
			} else {
				fmt.Fprintf(&b, " %3d \r\n", i+1)
			}
		}
	} else {
		for _, row := range st.Render() {
			b.WriteString(row)
			b.WriteString("\r\n")
		}
		b.WriteString("\r\n")
		if st.Solved() {
			fmt.Fprintf(&b, "Solved in %d moves, %d pushes. Enter: next level\r\n", st.Moves(), st.Pushes())
		} else {
			fmt.Fprintf(&b, "Level %d/%d  moves %d  pushes %d\r\n", lvl+1, levels.Count, st.Moves(), st.Pushes())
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
