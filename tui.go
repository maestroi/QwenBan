package main

import (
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

const (
	listHelp = "Up/Down or W/S select  Enter play  q quit"
	playHelp = "arrows/WASD move  u undo  r restart  Esc list  q quit"
	listWin  = 15 // levels shown at once in the list
)

// screenState is which screen the TUI shows.
type screenState int

const (
	screenList screenState = iota
	screenPlay
)

// ui is the TUI state: the current screen, the list selection and the level
// being played.
type ui struct {
	scr   screenState
	sel   int // selected level in the list
	lvl   int // level being played
	rows  []string
	board *game.Board
	drew  bool // a frame is already on screen (entry clear used)
}

// playTUI runs the terminal game: the level list, then play. It draws on an
// alternate screen and restores the terminal exactly on the way out.
func playTUI(level int, levelSet bool, stdin *os.File, stdout io.Writer) int {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "qwenban: terminal: %v\n", err)
		return 1
	}
	defer term.Restore(fd, old)
	fmt.Fprint(stdout, "\x1b[?1049h") // alternate screen
	fmt.Fprint(stdout, "\x1b[?25l")   // hide cursor
	defer func() {
		fmt.Fprint(stdout, "\x1b[?25h")   // show cursor
		fmt.Fprint(stdout, "\x1b[?1049l") // leave alternate screen
	}()

	keys := make(chan []byte, 64)
	go func() {
		buf := make([]byte, 16)
		for {
			n, err := stdin.Read(buf)
			if n > 0 {
				b := make([]byte, n)
				copy(b, buf[:n])
				keys <- b
			}
			if err != nil {
				close(keys)
				return
			}
		}
	}()

	quitSig := make(chan os.Signal, 1)
	signal.Notify(quitSig, os.Interrupt, syscall.SIGTERM)
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)

	u := &ui{sel: 1}
	if levelSet {
		u.startLevel(level)
	}
	tw, th := termSize(stdout)
	u.draw(stdout, tw, th)

	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case b, ok := <-keys:
			if !ok {
				return 0
			}
			if u.handleKey(b) {
				return 0
			}
			u.draw(stdout, tw, th)
		case <-quitSig:
			return 0
		case <-winch:
			tw, th = termSize(stdout)
			u.draw(stdout, tw, th) // a resize redraws the board
		case <-tick.C:
			w, h := termSize(stdout)
			if w != tw || h != th {
				tw, th = w, h
				u.draw(stdout, tw, th) // a resize redraws the board
			}
		}
	}
}

// startLevel loads level n and switches to the play screen.
func (u *ui) startLevel(n int) {
	rows, err := levels.Get(n)
	if err != nil {
		u.scr = screenList
		return
	}
	b, err := game.Load(rows)
	if err != nil { // built-in levels are known-good; stay safe
		u.scr = screenList
		return
	}
	u.lvl, u.sel, u.rows, u.board, u.scr = n, n, rows, b, screenPlay
}

// handleKey applies one key chunk; it returns true when the program quits.
func (u *ui) handleKey(k []byte) bool {
	if len(k) > 1 && k[0] == 0x1b && k[1] == '[' {
		switch k[2] {
		case 'A':
			return u.arrow(game.Up)
		case 'B':
			return u.arrow(game.Down)
		case 'C':
			return u.arrow(game.Right)
		case 'D':
			return u.arrow(game.Left)
		}
		return false
	}
	switch k[0] {
	case 0x1b: // Esc
		if u.scr == screenList {
			return true
		}
		u.scr, u.sel = screenList, u.lvl
	case '\r', '\n': // Enter
		switch u.scr {
		case screenList:
			u.startLevel(u.sel)
		case screenPlay:
			if u.board.Solved() {
				if u.lvl < levels.Count() {
					u.startLevel(u.lvl + 1)
				} else {
					u.scr = screenList // after 100, back to the list
				}
			}
		}
	case 'q', 'Q':
		return true
	case 'u', 'U':
		if u.scr == screenPlay {
			u.board.Undo()
		}
	case 'r', 'R':
		if u.scr == screenPlay {
			u.board, _ = game.Load(u.rows)
		}
	case 'w', 'W':
		return u.arrow(game.Up)
	case 's', 'S':
		return u.arrow(game.Down)
	case 'a', 'A':
		return u.arrow(game.Left)
	case 'd', 'D':
		return u.arrow(game.Right)
	}
	return false
}

// arrow applies a direction on the play screen and a selection move on the
// list; it never quits.
func (u *ui) arrow(d game.Dir) bool {
	switch u.scr {
	case screenPlay:
		u.board.Move(d)
	case screenList:
		if d == game.Up && u.sel > 1 {
			u.sel--
		}
		if d == game.Down && u.sel < levels.Count() {
			u.sel++
		}
	}
	return false
}

// draw redraws the whole screen in place: cursor home, overwrite each line
// with \x1b[K (erase to end of line) and \x1b[J once at the end to wipe
// anything a taller previous frame left below. The full-screen clear
// (\e[2J) is emitted once, on entry, never on a redraw.
func (u *ui) draw(w io.Writer, tw, th int) {
	var lines []string
	if u.scr == screenList {
		lines = u.listLines()
	} else {
		lines = u.playLines()
	}
	var b strings.Builder
	if !u.drew {
		u.drew = true
		b.WriteString("\x1b[H\x1b[2J")
	} else {
		b.WriteString("\x1b[H")
	}
	for i, ln := range lines {
		b.WriteString(ln)
		b.WriteString("\x1b[K")
		if i < len(lines)-1 {
			b.WriteString("\r\n")
		}
	}
	b.WriteString("\x1b[J")
	fmt.Fprint(w, b.String())
}

func (u *ui) listLines() []string {
	lo := u.sel - listWin/2
	if lo < 1 {
		lo = 1
	}
	if lo+listWin-1 > levels.Count() {
		lo = levels.Count() - listWin + 1
	}
	hi := lo + listWin - 1
	if hi > levels.Count() {
		hi = levels.Count()
	}
	lines := []string{
		fmt.Sprintf("qwenban - Sokoban, %d Boxoban levels", levels.Count()),
		fmt.Sprintf("Levels %d–%d of %d", lo, hi, levels.Count()),
		"",
	}
	for n := lo; n <= hi; n++ {
		mark := "  "
		if n == u.sel {
			mark = "> "
		}
		lines = append(lines, fmt.Sprintf("%s%3d", mark, n))
	}
	return append(lines, "", listHelp)
}

func (u *ui) playLines() []string {
	lines := append([]string{}, u.board.Render()...)
	moves, pushes := u.board.Counters()
	lines = append(lines, "")
	if u.board.Solved() {
		lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", moves, pushes))
	} else {
		lines = append(lines, fmt.Sprintf("Level %d/%d  moves %d  pushes %d", u.lvl, levels.Count(), moves, pushes))
	}
	return append(lines, playHelp)
}

// termSize returns the terminal width and height, or 0,0 when unknown.
func termSize(w io.Writer) (int, int) {
	f, ok := w.(*os.File)
	if !ok {
		return 0, 0
	}
	cols, rows, err := term.GetSize(int(f.Fd()))
	if err != nil {
		return 0, 0
	}
	return cols, rows
}
