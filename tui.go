package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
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

// tui holds the terminal state: which screen is up, the level source it
// plays (the embedded levels or a file's), the selection on the list, the
// running game, the current hint and the progress store.
type tui struct {
	fd       int
	oldState *term.State
	winch    chan os.Signal
	mode     string // "list" or "play"
	levels   []Board
	title    string
	store    *progressStore
	level    int // level being played (1-based)
	sel      int // selected level on the list (0-based)
	g        *Game
	hint     *push // the next push to suggest, nil when none
	noSol    bool  // the current position cannot be solved any more
}

// runTUI starts the terminal game on the embedded levels. startLevel
// decides whether the list or a given level comes up first.
func runTUI(startLevel bool, level int) int {
	return runTUISource("builtin", "qwenban - Sokoban: levels 1-100",
		parsedLevels, startLevel, level)
}

// runTUIFile starts the terminal game on a level file's levels: a list
// titled by the file name, numbered from 1, played like the built-in ones.
func runTUIFile(path string, levels []Board) int {
	title := fmt.Sprintf("qwenban - Sokoban: %s levels 1-%d", filepath.Base(path), len(levels))
	return runTUISource(path, title, levels, false, 0)
}

// runTUISource runs the game on one level source. It always leaves the
// terminal as it was.
func runTUISource(key, title string, levels []Board, startLevel bool, level int) int {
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
		levels:   levels,
		title:    title,
		store:    openProgress(key),
		sel:      0,
	}
	if startLevel {
		if level < 1 || level > len(levels) {
			fmt.Fprintf(os.Stderr, "qwenban: level %d out of range (want 1-%d)\n", level, len(levels))
			term.Restore(fd, old)
			return 1
		}
		t.mode, t.level, t.g = "play", level, NewGame(levels[level-1])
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
			t.hint, t.noSol = nil, false
			continue
		}
		switch c {
		case 'q', 'Q':
			return true
		case '\r', '\n':
			if t.mode == "list" {
				t.startLevel(t.sel + 1)
			} else if t.g.Solved() {
				if t.level < len(t.levels) {
					t.startLevel(t.level + 1)
				} else {
					t.mode = "list" // after the last level, back to the list
				}
			}
		case 'u', 'U':
			if t.mode == "play" {
				t.g.Undo()
				t.hint, t.noSol = nil, false
			}
		case 'r', 'R':
			if t.mode == "play" {
				t.g.Restart()
				t.hint, t.noSol = nil, false
			}
		case 'h', 'H':
			if t.mode == "play" && !t.g.Solved() {
				t.showHint()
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

// showHint solves from the current position: the hint names the first
// push of that solution and the board marks its box; a position that
// cannot be solved any more says so.
func (t *tui) showHint() {
	_, first, ok := Solve(t.g.Board())
	if !ok {
		t.hint, t.noSol = nil, true
		return
	}
	t.hint, t.noSol = first, false
}

// arrow is one arrow/WASD press: it moves the selection on the list, or
// the player on the board (a blocked move counts nothing). Solving a level
// records its result.
func (t *tui) arrow(dx, dy int) {
	if t.mode == "list" {
		sel := t.sel + dy*10 + dx
		if sel < 0 {
			sel = 0
		}
		if sel > len(t.levels)-1 {
			sel = len(t.levels) - 1
		}
		t.sel = sel
		return
	}
	if t.g.Solved() {
		return // the level is done; u, r, h, Enter, Esc and q still work
	}
	if t.g.Move(dx, dy) {
		t.hint, t.noSol = nil, false
		if t.g.Solved() {
			t.store.Record(t.level, bestResult{Moves: t.g.Moves(), Pushes: t.g.Pushes()})
			t.store.Save()
		}
	}
}

func (t *tui) startLevel(n int) {
	if n < 1 || n > len(t.levels) {
		t.mode = "list"
		return
	}
	t.mode, t.level, t.g = "play", n, NewGame(t.levels[n-1])
	t.hint, t.noSol = nil, false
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
	lines := []string{t.title, ""}
	n := len(t.levels)
	for row := 0; row*10 < n; row++ {
		var sb strings.Builder
		for col := 0; col < 10 && row*10+col < n; col++ {
			i := row*10 + col
			cell := fmt.Sprintf("%3d ", i+1)
			if _, ok := t.store.Best(i + 1); ok {
				cell = "✓" + fmt.Sprintf("%2d ", i+1) // solved: marked, numbered from 1
			}
			if i == t.sel {
				cell = reverseOn + cell + reverseOff
			}
			sb.WriteString(cell)
		}
		lines = append(lines, sb.String())
	}
	lines = append(lines, "")
	if r, ok := t.store.Best(t.sel + 1); ok {
		lines = append(lines, fmt.Sprintf("✓ %d: best %d moves", t.sel+1, r.Moves))
	}
	lines = append(lines, "arrows/WASD move  Enter start  q quit")
	return lines
}

func (t *tui) playLines() []string {
	lines := []string{""}
	lines = append(lines, t.boardLines()...)
	lines = append(lines, "")
	switch {
	case t.g.Solved():
		lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level",
			t.g.Moves(), t.g.Pushes()))
	case t.hint != nil:
		lines = append(lines, fmt.Sprintf("hint: push the box at row %d, column %d %s",
			t.hint.by+1, t.hint.bx+1, dirName(t.hint.dx, t.hint.dy)))
	case t.noSol:
		lines = append(lines, "no solution from here: u undo, r restart")
	default:
		lines = append(lines, fmt.Sprintf("Level %d/%d  moves %d  pushes %d",
			t.level, len(t.levels), t.g.Moves(), t.g.Pushes()))
	}
	lines = append(lines, "arrows/WASD move  u undo  r restart  Esc list  q quit")
	return lines
}

// boardLines renders the board; with a hint up, the box to push next is
// marked in reverse video.
func (t *tui) boardLines() []string {
	rows := t.g.Board().Render()
	if t.hint == nil {
		return rows
	}
	for y := range rows {
		if y != t.hint.by {
			continue
		}
		x := t.hint.bx
		// Every cell is one ASCII byte in Render's rows, so the mark
		// splices safely around it.
		rows[y] = rows[y][:x] + reverseOn + rows[y][x:x+1] + reverseOff + rows[y][x+1:]
	}
	return rows
}
