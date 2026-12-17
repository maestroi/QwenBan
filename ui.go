package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"qwenban/internal/game"
	"qwenban/internal/levels"
)

// The two screens: the level list and a level being played.
const (
	modeList = iota
	modeLevel
)

type ui struct {
	mode     int
	selected int // list selection, 1-100
	level    int // level being played, 1-100
	g        *game.State
}

const keyHint = "arrows/WASD move  u undo  r restart  Esc list  q quit"
const listHint = "arrows/W-S select  Enter play  q/Esc quit"

// runTUI plays the game on the terminal: level list, or the level given
// by startLevel (0 = start at the list). The terminal is put in raw mode
// on an alternate screen and restored exactly on the way out.
func runTUI(startLevel int) error {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return errors.New("not a terminal (use --headless to play without one)")
	}
	defer term.Restore(fd, old)

	out := os.Stdout
	fmt.Fprint(out, "\x1b[?1049h\x1b[2J\x1b[?25l")
	defer fmt.Fprint(out, "\x1b[?25h\x1b[?1049l")

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	keys := make(chan byte, 256)
	go func() {
		b := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(b)
			if n > 0 {
				keys <- b[0]
			}
			if err != nil {
				close(keys)
				return
			}
		}
	}()

	u := &ui{mode: modeList, selected: 1}
	if startLevel > 0 {
		if err := u.startLevel(startLevel); err != nil {
			return err
		}
	}
	for {
		draw(out, u)
		select {
		case <-winch:
			// Redraw the board in place at the new size.
		case b, ok := <-keys:
			if !ok {
				return nil
			}
			if quit := u.key(b, keys); quit {
				return nil
			}
		}
	}
}

// startLevel begins level n (1-based).
func (u *ui) startLevel(n int) error {
	rows, err := levels.Level(n)
	if err != nil {
		return err
	}
	u.mode, u.level, u.g, u.selected = modeLevel, n, game.New(rows), n
	return nil
}

// key handles one input byte; escape sequences are collected from keys.
// It reports whether the game should quit.
func (u *ui) key(b byte, keys <-chan byte) bool {
	switch b {
	case 'q':
		return true
	case '\r', '\n':
		u.enter()
	case 'u':
		if u.mode == modeLevel {
			u.g.Undo()
		}
	case 'r':
		if u.mode == modeLevel {
			u.g.Restart()
		}
	case 0x03: // Ctrl-C, in case raw mode got in the way
		return true
	case 'w', 'W':
		u.move(game.Up)
	case 's', 'S':
		u.move(game.Down)
	case 'a', 'A':
		u.move(game.Left)
	case 'd', 'D':
		u.move(game.Right)
	case 0x1b:
		return u.escape(keys)
	}
	return false
}

// escape reads what follows a lone Escape: an arrow key (ESC [ A-D or
// ESC O A-D) or nothing at all. It reports whether the game should quit:
// a lone Escape leaves a level for the list, and quits from the list.
func (u *ui) escape(keys <-chan byte) bool {
	timeout := time.After(100 * time.Millisecond)
	for {
		select {
		case b, ok := <-keys:
			if !ok {
				return true
			}
			switch b {
			case '[', 'O':
				// start of an arrow sequence, read the final letter
			case 'A':
				u.move(game.Up)
				return false
			case 'B':
				u.move(game.Down)
				return false
			case 'C':
				u.move(game.Right)
				return false
			case 'D':
				u.move(game.Left)
				return false
			default:
				return false // unknown sequence, drop it
			}
			timeout = time.After(100 * time.Millisecond)
		case <-timeout:
			if u.mode == modeLevel {
				u.mode, u.level, u.g = modeList, 0, nil
				return false
			}
			return true // lone Escape on the list quits
		}
	}
}

// move moves the player, or the list selection, in dir.
func (u *ui) move(dir game.Dir) {
	if u.mode == modeLevel {
		u.g.Move(dir)
		return
	}
	dr, dc := dir.Delta()
	sel := u.selected + dr*10 + dc
	if sel < 1 {
		sel = 1
	}
	if sel > levels.Count() {
		sel = levels.Count()
	}
	u.selected = sel
}

// enter plays the selected level, or the next level when solved.
func (u *ui) enter() {
	if u.mode == modeList {
		u.startLevel(u.selected)
		return
	}
	if u.g.Solved() {
		if u.level >= levels.Count() {
			u.mode, u.level, u.g = modeList, 0, nil
			return
		}
		u.startLevel(u.level + 1)
	}
}

// draw paints the whole screen in place from the top-left corner: every
// row is positioned and erased to end-of-line, blank rows included, so
// nothing of the other screen is left behind and nothing clears the
// screen (only the entry clear in runTUI does that).
func draw(out io.Writer, u *ui) {
	var b strings.Builder
	b.WriteString("\x1b[H")
	lines := make([]string, 0, 14)
	if u.mode == modeList {
		lines = append(lines, "qwenban - levels 1-100", "")
		for row := 0; row < 10; row++ {
			parts := make([]string, 0, 10)
			for col := 0; col < 10; col++ {
				n := row*10 + col + 1
				if n > levels.Count() {
					break
				}
				if n == u.selected {
					parts = append(parts, fmt.Sprintf("[%3d]", n))
				} else {
					parts = append(parts, fmt.Sprintf(" %3d ", n))
				}
			}
			lines = append(lines, strings.Join(parts, "  "))
		}
		lines = append(lines, "", listHint)
	} else {
		lines = append(lines, u.g.Render()...)
		for len(lines) < 11 {
			lines = append(lines, "")
		}
		lines = append(lines, fmt.Sprintf("Level %d/100  moves %d  pushes %d", u.level, u.g.Moves(), u.g.Pushes()))
		if u.g.Solved() {
			lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", u.g.Moves(), u.g.Pushes()))
		} else {
			lines = append(lines, keyHint)
		}
		lines = append(lines, "")
	}
	for i, text := range lines {
		fmt.Fprintf(&b, "\x1b[%d;1H%s\x1b[K", i+1, text)
	}
	b.WriteString("\x1b[0m")
	io.WriteString(out, b.String())
}
