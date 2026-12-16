package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"
)

const (
	esc        = "\x1b"
	hideCur    = "\x1b[?25l"
	showCur    = "\x1b[?25h"
	altOn      = "\x1b[?1049h"
	altOff     = "\x1b[?1049l"
	reverseOn  = "\x1b[7m"
	reverseOff = "\x1b[0m"
)

func isTerminal(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

// tui holds the terminal state: which screen is up, the selected level on
// the list, and the running game.
type tui struct {
	fd       int
	oldState *term.State
	winch    chan os.Signal
	mode     string // "list" or "play"
	level    int    // level being played (1-100)
	sel      int    // selected level on the list (0-99)
	g        *Game
}

// runTUI starts the terminal game. startLevel decides whether the list or
// a given level comes up first. It always leaves the terminal as it was.
func runTUI(startLevel bool, level int) int {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "qwenban: cannot enter raw mode: %v\n", err)
		return 1
	}
	t := &tui{
		fd:       fd,
		oldState: old,
		winch:    make(chan os.Signal, 1),
		mode:     "list",
		sel:      0,
	}
	if startLevel {
		b, err := Level(level)
		if err != nil { // cannot happen: run() validated the level
			fmt.Fprintf(os.Stderr, "qwenban: %v\n", err)
			term.Restore(fd, old)
			return 1
		}
		t.mode, t.level, t.g = "play", level, NewGame(b)
	}
	signal.Notify(t.winch, syscall.SIGWINCH)
	defer signal.Stop(t.winch)
	defer t.restore()

	fmt.Fprint(os.Stdout, altOn+hideCur)
	keys := make(chan []byte, 16)
	go func() {
		for {
			buf := make([]byte, 64)
			n, err := os.Stdin.Read(buf)
			if err != nil {
				close(keys)
				return
			}
			keys <- buf[:n]
		}
	}()

	for {
		t.draw()
		select {
		case chunk, ok := <-keys:
			if !ok {
				return 0
			}
			if t.handle(chunk) {
				return 0
			}
		case <-t.winch: // terminal resized: redraw
		}
	}
}

// restore leaves the alternate screen and puts the terminal back: cursor
// shown, raw mode off, screen as it was.
func (t *tui) restore() {
	fmt.Fprint(os.Stdout, showCur+altOff)
	_ = term.Restore(t.fd, t.oldState)
}

// handle interprets one chunk of input and reports whether to quit.
func (t *tui) handle(chunk []byte) bool {
	for i := 0; i < len(chunk); i++ {
		c := chunk[i]
		if c == 0x1b { // ESC: alone it is the Esc key, followed by [x it is an arrow
			if i+2 < len(chunk) && chunk[i+1] == '[' {
				switch chunk[i+2] {
				case 'A':
					t.arrow(0, -1)
				case 'B':
					t.arrow(0, 1)
				case 'C':
					t.arrow(1, 0)
				case 'D':
					t.arrow(-1, 0)
				}
				i += 2
				continue
			}
			if t.mode == "list" {
				return true // Esc quits from the list
			}
			t.mode = "list" // Esc from a level goes back to the list
			continue
		}
		switch c {
		case 'q', 'Q':
			return true
		case '\r', '\n':
			if t.mode == "list" {
				t.startLevel(t.sel + 1)
			} else if t.g.Solved() {
				if t.level < 100 {
					t.startLevel(t.level + 1)
				} else {
					t.mode = "list" // after level 100, back to the list
				}
			}
		case 'u', 'U':
			if t.mode == "play" {
				t.g.Undo()
			}
		case 'r', 'R':
			if t.mode == "play" {
				t.g.Restart()
			}
		case 'w', 'W':
			t.arrow(0, -1)
		case 's', 'S':
			t.arrow(0, 1)
		case 'a', 'A':
			t.arrow(-1, 0)
		case 'd', 'D':
			t.arrow(1, 0)
		}
	}
	return false
}

// arrow is one arrow/WASD press: it moves the selection on the list, or
// the player on the board (a blocked move counts nothing).
func (t *tui) arrow(dx, dy int) {
	if t.mode == "list" {
		sel := t.sel + dy*10 + dx
		if sel < 0 {
			sel = 0
		}
		if sel > 99 {
			sel = 99
		}
		t.sel = sel
		return
	}
	if t.g.Solved() {
		return // the level is done; u, r, Enter, Esc and q still work
	}
	t.g.Move(dx, dy)
}

func (t *tui) startLevel(n int) {
	b, err := Level(n)
	if err != nil {
		t.mode = "list"
		return
	}
	t.mode, t.level, t.g = "play", n, NewGame(b)
}

// draw paints the current screen in place: home cursor, one write, whole
// frame, no scrolling.
func (t *tui) draw() {
	w, h, err := term.GetSize(t.fd)
	if err != nil || w <= 0 || h <= 0 {
		w, h = 80, 24
	}
	var lines []string
	if t.mode == "list" {
		lines = t.listLines()
	} else {
		lines = t.playLines()
	}
	var sb strings.Builder
	sb.WriteString(esc + "[H")
	for y := 0; y < h && y < len(lines); y++ {
		fmt.Fprintf(&sb, "\x1b[%d;1H\x1b[2K%s", y+1, lines[y])
	}
	for y := len(lines); y < h; y++ { // clear leftovers below the frame
		fmt.Fprintf(&sb, "\x1b[%d;1H\x1b[2K", y+1)
	}
	fmt.Fprint(os.Stdout, sb.String())
}

func (t *tui) listLines() []string {
	lines := []string{"qwenban - Sokoban: levels 1-100", ""}
	for row := 0; row < 10; row++ {
		var sb strings.Builder
		for col := 0; col < 10; col++ {
			n := row*10 + col + 1
			cell := fmt.Sprintf("%3d ", n)
			if n-1 == t.sel {
				cell = reverseOn + cell + reverseOff
			}
			sb.WriteString(cell)
		}
		lines = append(lines, sb.String())
	}
	lines = append(lines, "", "arrows/WASD move  Enter start  q quit")
	return lines
}

func (t *tui) playLines() []string {
	lines := []string{""}
	lines = append(lines, t.g.Board().Render()...)
	lines = append(lines, "")
	if t.g.Solved() {
		lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level",
			t.g.Moves(), t.g.Pushes()))
	} else {
		lines = append(lines, fmt.Sprintf("Level %d/100  moves %d  pushes %d",
			t.level, t.g.Moves(), t.g.Pushes()))
	}
	lines = append(lines, "arrows/WASD move  u undo  r restart  Esc list  q quit")
	return lines
}
