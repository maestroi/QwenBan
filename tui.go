package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"qwenban/internal/game"
	"qwenban/internal/levels"
	"qwenban/internal/progress"
	"qwenban/internal/solve"
	"qwenban/internal/xsb"
)

const (
	listHelp = "Up/Down or W/S select  Enter play  q quit"
	playHelp = "arrows/WASD move  h hint  u undo  r restart  Esc list  q quit"
	listWin  = 15 // levels shown at once in the list
)

// screenState is which screen the TUI shows.
type screenState int

const (
	screenList screenState = iota
	screenPlay
)

// source is a set of levels to play: the built-in 100 or the levels of one
// file. The progress store is keyed by Source.Key.
type source interface {
	Title() string                // the list's title line
	Count() int                   // number of levels
	Rows(n int) ([]string, error) // the rows of level n, 1-based
	Key() string                  // progress store identity
}

// builtin is the embedded set of 100 Boxoban levels.
type builtin struct{}

func (builtin) Title() string {
	return fmt.Sprintf("qwenban - Sokoban, %d Boxoban levels", levels.Count())
}
func (builtin) Count() int { return levels.Count() }
func (builtin) Rows(n int) ([]string, error) {
	return levels.Get(n)
}
func (builtin) Key() string { return "builtin" }

// fileSource is the list of levels of one parsed level file.
type fileSource struct {
	path   string
	levels []xsb.Level
}

func (f fileSource) Title() string {
	noun := "levels"
	if len(f.levels) == 1 {
		noun = "level"
	}
	return fmt.Sprintf("qwenban - Sokoban, %d %s from %s", len(f.levels), noun, filepath.Base(f.path))
}
func (f fileSource) Count() int { return len(f.levels) }
func (f fileSource) Rows(n int) ([]string, error) {
	if n < 1 || n > len(f.levels) {
		return nil, fmt.Errorf("level %d out of range 1..%d", n, len(f.levels))
	}
	return f.levels[n-1].Rows, nil
}
func (f fileSource) Key() string {
	if abs, err := filepath.Abs(f.path); err == nil {
		return abs
	}
	return f.path
}

// ui is the TUI state: the current screen, the list selection, the level
// being played, its source, the progress store and the current hint.
type ui struct {
	src     source // nil means the built-in levels (tests construct ui directly)
	scr     screenState
	sel     int // selected level in the list
	lvl     int // level being played
	rows    []string
	board   *game.Board
	store   *progress.Store
	hint    *solve.Push // the box to push next, when a hint is shown
	hintMsg string      // the status line's hint message
	drew    bool        // a frame is already on screen (entry clear used)
}

// source returns the level source, falling back to the built-ins.
func (u *ui) source() source {
	if u.src == nil {
		return builtin{}
	}
	return u.src
}

// playTUI runs the terminal game: the level list of src, then play. It
// draws on an alternate screen and restores the terminal exactly on the way
// out.
func playTUI(src source, level int, levelSet bool, stdin *os.File, stdout io.Writer) int {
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

	u := &ui{sel: 1, src: src, store: progress.Open(src.Key())}
	defer u.store.Save() // progress survives the session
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

// startLevel loads level n of the source and switches to the play screen.
func (u *ui) startLevel(n int) {
	rows, err := u.source().Rows(n)
	if err != nil {
		u.scr = screenList
		return
	}
	b, err := game.Load(rows)
	if err != nil { // sources are validated up front; stay safe
		u.scr = screenList
		return
	}
	u.lvl, u.sel, u.rows, u.board, u.scr = n, n, rows, b, screenPlay
	u.hint, u.hintMsg = nil, ""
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
		u.hint, u.hintMsg = nil, ""
	case '\r', '\n': // Enter
		switch u.scr {
		case screenList:
			u.startLevel(u.sel)
		case screenPlay:
			if u.board.Solved() {
				if u.lvl < u.source().Count() {
					u.startLevel(u.lvl + 1)
				} else {
					u.scr = screenList // after the last level, back to the list
				}
			}
		}
	case 'q', 'Q':
		return true
	case 'h', 'H':
		if u.scr == screenPlay && !u.board.Solved() {
			u.showHint()
		}
	case 'u', 'U':
		if u.scr == screenPlay {
			u.board.Undo()
			u.hint, u.hintMsg = nil, ""
		}
	case 'r', 'R':
		if u.scr == screenPlay {
			u.board, _ = game.Load(u.rows)
			u.hint, u.hintMsg = nil, ""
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
// list; it never quits. A move clears the hint and records a solve.
func (u *ui) arrow(d game.Dir) bool {
	switch u.scr {
	case screenPlay:
		if moved, _ := u.board.Move(d); moved {
			u.hint, u.hintMsg = nil, ""
			if u.board.Solved() {
				u.recordSolved()
			}
		}
	case screenList:
		if d == game.Up && u.sel > 1 {
			u.sel--
		}
		if d == game.Down && u.sel < u.source().Count() {
			u.sel++
		}
	}
	return false
}

// showHint solves the current position and marks the box to push next, or
// says the position cannot be solved any more.
func (u *ui) showHint() {
	res, ok := solve.SolveBoard(u.board.Pos())
	if !ok {
		u.hint, u.hintMsg = nil, "no solution from here: u undo, r restart"
		return
	}
	if res.FirstPush == nil {
		u.hint, u.hintMsg = nil, "" // solved: nothing left to hint
		return
	}
	u.hint = res.FirstPush
	u.hintMsg = fmt.Sprintf("hint: push the box at row %d, column %d %s",
		res.FirstPush.Row+1, res.FirstPush.Col+1, dirWord(res.FirstPush.Dir))
}

func dirWord(d game.Dir) string {
	switch d {
	case game.Up:
		return "up"
	case game.Down:
		return "down"
	case game.Left:
		return "left"
	}
	return "right"
}

// recordSolved notes the solve in the progress store (best effort).
func (u *ui) recordSolved() {
	if u.store == nil {
		return
	}
	moves, _ := u.board.Counters()
	u.store.Record(u.lvl, moves)
	u.store.Save()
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
	src := u.source()
	count := src.Count()
	lo := u.sel - listWin/2
	if lo < 1 {
		lo = 1
	}
	if lo+listWin-1 > count {
		lo = count - listWin + 1
		if lo < 1 {
			lo = 1
		}
	}
	hi := lo + listWin - 1
	if hi > count {
		hi = count
	}
	lines := []string{
		src.Title(),
		fmt.Sprintf("Levels %d–%d of %d", lo, hi, count),
		"",
	}
	for n := lo; n <= hi; n++ {
		mark := "  "
		if n == u.sel {
			mark = "> "
		}
		entry := fmt.Sprintf("%3d", n)
		if u.store != nil {
			if best, ok := u.store.Best(n); ok {
				entry += fmt.Sprintf(" ✓ best %d moves", best)
			}
		}
		lines = append(lines, mark+entry)
	}
	return append(lines, "", listHelp)
}

func (u *ui) playLines() []string {
	rows := u.board.Render()
	if u.hint != nil {
		rows = markHint(rows, u.hint)
	}
	lines := append([]string{}, rows...)
	moves, pushes := u.board.Counters()
	lines = append(lines, "")
	switch {
	case u.hintMsg != "":
		lines = append(lines, u.hintMsg)
	case u.board.Solved():
		lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", moves, pushes))
	default:
		lines = append(lines, fmt.Sprintf("Level %d/%d  moves %d  pushes %d", u.lvl, u.source().Count(), moves, pushes))
	}
	return append(lines, playHelp)
}

// markHint returns the board rows with the hinted box's square in reverse
// video, so the person sees which box to push next.
func markHint(rows []string, p *solve.Push) []string {
	if p.Row < 0 || p.Row >= len(rows) {
		return rows
	}
	r := rows[p.Row]
	if p.Col < 0 || p.Col >= len(r) {
		return rows
	}
	out := append([]string{}, rows...)
	out[p.Row] = r[:p.Col] + "\x1b[7m" + r[p.Col:p.Col+1] + "\x1b[27m" + r[p.Col+1:]
	return out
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
