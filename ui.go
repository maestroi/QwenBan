package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/term"

	"qwenban/levels"
	"qwenban/progress"
	"qwenban/sokoban"
	"qwenban/solver"
)

// key is one parsed key press.
type key int

const (
	keyNone key = iota
	keyUp
	keyDown
	keyLeft
	keyRight
	keyEnter
	keyUndo
	keyRestart
	keyHint // h: show the next push from here
	keyEsc  // lone Esc: quits from the list, goes to the list from a level
	keyQuit // q from anywhere
)

// source is a level set the UI can play: the built-in levels or a level file.
type source interface {
	Title() string
	Count() int
	Rows(n int) ([]string, error) // 1-based
}

// builtinSrc is the 100 embedded Boxoban levels.
type builtinSrc struct{}

func (builtinSrc) Title() string                { return "qwenban - levels 1-100 (Boxoban)" }
func (builtinSrc) Count() int                   { return levels.Count() }
func (builtinSrc) Rows(n int) ([]string, error) { return levels.Level(n) }

// fileSrc is a level file played with `qwenban play FILE`.
type fileSrc struct {
	path   string
	levels [][]string
}

func (s *fileSrc) Title() string {
	return fmt.Sprintf("qwenban - %s  levels 1-%d", filepath.Base(s.path), len(s.levels))
}
func (s *fileSrc) Count() int { return len(s.levels) }
func (s *fileSrc) Rows(n int) ([]string, error) {
	if n < 1 || n > len(s.levels) {
		return nil, fmt.Errorf("level %d out of range 1-%d", n, len(s.levels))
	}
	return s.levels[n-1], nil
}

// ui holds the terminal state: which view is shown, the selection in the
// list, the board in play, the current hint and the progress store.
type ui struct {
	src     source // nil: the built-in levels
	store   *progress.Store
	sel     int // 0-based selected level in the list
	level   int // 1-based level being played, 0 = list
	board   *sokoban.Board
	hintMsg string       // status line override while a hint shows
	hintAt  *solver.Push // the box the hint marks, nil when none
	keys    chan byte    // bytes read from stdin by a goroutine
	out     *bufio.Writer
}

// srcOrDefault returns the level set: the UI's source, or the built-ins.
func (u *ui) srcOrDefault() source {
	if u.src == nil {
		return builtinSrc{}
	}
	return u.src
}

// runUI plays the game in the terminal: src nil means the built-in levels,
// startLevel 0 opens the level list, 1.. starts that level directly. It
// restores the terminal (screen, cursor, raw mode) before returning, however
// it ends.
func runUI(src source, store *progress.Store, startLevel int) error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return fmt.Errorf("not a terminal; use --headless --level N --moves ... to play scripted")
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("raw mode: %w", err)
	}
	u := &ui{src: src, store: store, keys: make(chan byte, 256), out: bufio.NewWriter(os.Stdout)}
	defer func() {
		u.out.Flush()
		term.Restore(fd, old)
		fmt.Fprint(os.Stdout, "\x1b[?25h\x1b[?1049l") // show cursor, leave alt screen
		u.out.Flush()
	}()
	// alternate screen, cleared, cursor hidden
	u.out.WriteString("\x1b[?1049h\x1b[2J\x1b[?25l")
	u.out.Flush()

	if startLevel > 0 {
		if err := u.startLevel(startLevel); err != nil {
			return err
		}
	}

	go u.readLoop(bufio.NewReader(os.Stdin))
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	for {
		u.draw()
		select {
		case b, ok := <-u.keys:
			if !ok { // stdin closed
				return nil
			}
			if k := u.parseKey(b); k != keyNone {
				if quit := u.handle(k); quit {
					return nil
				}
			}
		case <-winch: // terminal resized: redraw (draw runs at loop top)
		}
	}
}

// readLoop forwards stdin bytes to u.keys until stdin closes.
func (u *ui) readLoop(r *bufio.Reader) {
	for {
		b, err := r.ReadByte()
		if err != nil {
			close(u.keys)
			return
		}
		u.keys <- b
	}
}

// parseKey turns one raw byte into a key; escape sequences are resolved here
// (arrows are ESC [ A/B/C/D). A lone ESC needs a short wait to tell it from
// the start of a sequence.
func (u *ui) parseKey(b byte) key {
	switch b {
	case '\r', '\n':
		return keyEnter
	case 'q', 'Q':
		return keyQuit
	case 'u', 'U':
		return keyUndo
	case 'r', 'R':
		return keyRestart
	case 'h', 'H':
		return keyHint
	case 'w', 'W':
		return keyUp
	case 's', 'S':
		return keyDown
	case 'a', 'A':
		return keyLeft
	case 'd', 'D':
		return keyRight
	case 0x1b: // ESC: alone, or the start of a sequence
		select {
		case b2 := <-u.keys:
			if b2 != '[' {
				return keyNone
			}
			select {
			case b3 := <-u.keys:
				switch b3 {
				case 'A':
					return keyUp
				case 'B':
					return keyDown
				case 'C':
					return keyRight
				case 'D':
					return keyLeft
				}
				return keyNone
			case <-time.After(50 * time.Millisecond):
				return keyNone
			}
		case <-time.After(50 * time.Millisecond):
			return keyEsc
		}
	}
	return keyNone
}

// handle applies one key to the current view; it returns true when the game
// should quit.
func (u *ui) handle(k key) bool {
	switch k {
	case keyEsc:
		if u.level == 0 {
			return true // Esc quits from the list
		}
		u.level = 0 // Esc from a level: back to the list
		u.clearHint()
		return false
	case keyQuit:
		return true
	}
	if u.level == 0 { // list view
		switch k {
		case keyUp:
			if u.sel > 0 {
				u.sel--
			}
		case keyDown:
			if n := u.srcOrDefault().Count() - 1; u.sel < n {
				u.sel++
			}
		case keyEnter:
			if err := u.startLevel(u.sel + 1); err != nil {
				return false
			}
		}
		return false
	}
	// level view
	switch k {
	case keyUp:
		u.applyMove(sokoban.Up)
	case keyDown:
		u.applyMove(sokoban.Down)
	case keyLeft:
		u.applyMove(sokoban.Left)
	case keyRight:
		u.applyMove(sokoban.Right)
	case keyUndo:
		u.board.Undo() // works after solved too
		u.clearHint()
	case keyRestart:
		u.board.Restart()
		u.clearHint()
	case keyHint:
		u.showHint()
	case keyEnter:
		if u.board.Solved() { // next level; after the last, back to the list
			if u.level >= u.srcOrDefault().Count() {
				u.level = 0
			} else {
				if err := u.startLevel(u.level + 1); err != nil {
					return false
				}
			}
		}
	}
	return false
}

// applyMove steps the board, clears the hint and records a new best when the
// move solves the level.
func (u *ui) applyMove(m sokoban.Move) {
	u.clearHint()
	was := u.board.Solved()
	u.board.Move(m)
	if !was && u.board.Solved() {
		u.recordBest()
	}
}

// recordBest saves the solved level's result when it is a new best.
func (u *ui) recordBest() {
	if u.store == nil {
		return
	}
	if _, err := u.store.Record(u.level, u.board.Moves(), u.board.Pushes()); err != nil {
		// progress is best effort: the game keeps playing without it
		_ = err
	}
}

// showHint solves from the current position and marks the next push: the
// status line names it and the board marks its box. From a position that
// cannot be solved any more it says so.
func (u *ui) showHint() {
	if u.board.Solved() {
		return // nothing to hint: the solved line stays
	}
	push, err := solver.PushFrom(u.board.Rows())
	switch {
	case err == nil:
		u.hintAt = &push
		u.hintMsg = fmt.Sprintf("hint: push the box at row %d, column %d %s",
			push.Row+1, push.Col+1, dirName(push.Dir))
	case errors.Is(err, solver.ErrNoSolution):
		u.hintAt = nil
		u.hintMsg = "no solution from here: u undo, r restart"
	default:
		u.hintAt = nil
		u.hintMsg = "" // a position the solver cannot read: no hint
	}
}

// dirName names a move the way the hint status line does.
func dirName(m sokoban.Move) string {
	switch m {
	case sokoban.Up:
		return "up"
	case sokoban.Down:
		return "down"
	case sokoban.Left:
		return "left"
	case sokoban.Right:
		return "right"
	}
	return "?"
}

// clearHint drops any shown hint; every move, undo, restart and level change
// does, so a hint never outlives the position it described.
func (u *ui) clearHint() {
	u.hintMsg = ""
	u.hintAt = nil
}

// startLevel loads level n (1-based) into play.
func (u *ui) startLevel(n int) error {
	rows, err := u.srcOrDefault().Rows(n)
	if err != nil {
		return err
	}
	board, err := sokoban.New(rows)
	if err != nil {
		return err
	}
	u.board = board
	u.level = n
	u.sel = n - 1
	u.clearHint()
	return nil
}

// draw repaints the whole screen in place (home + clear, no scroll).
func (u *ui) draw() {
	var sb strings.Builder
	sb.WriteString("\x1b[H\x1b[2J")
	if u.level == 0 {
		u.drawList(&sb)
	} else {
		u.drawLevel(&sb)
	}
	sb.WriteString("\x1b[H") // park the cursor; the last line has no newline, so nothing scrolls
	u.out.WriteString(sb.String())
	u.out.Flush()
}

// drawList shows the levels with the selection and their best results, a
// window around the selection.
func (u *ui) drawList(sb *strings.Builder) {
	h, _ := winsize()
	window := h - 4 // title, blank, blank, hint line
	if window < 1 {
		window = 1
	}
	src := u.srcOrDefault()
	total := src.Count()
	start := u.sel - window/2
	if start < 0 {
		start = 0
	}
	if start+window > total {
		start = total - window
		if start < 0 {
			start = 0
		}
	}
	fmt.Fprintf(sb, "%s\r\n\r\n", src.Title())
	for n := start + 1; n <= start+window && n <= total; n++ {
		mark := "  "
		if n-1 == u.sel {
			mark = "> "
		}
		best := ""
		if u.store != nil {
			if b, ok := u.store.Best(n); ok {
				best = fmt.Sprintf(" ✓ best %d moves", b.Moves)
			}
		}
		fmt.Fprintf(sb, "%s%3d%s\r\n", mark, n, best)
	}
	sb.WriteString("\r\nup/down or W/S select  Enter play  q or Esc quit")
}

// drawLevel shows the board, the status line and the key line. A shown hint
// replaces the status line and marks its box on the board.
func (u *ui) drawLevel(sb *strings.Builder) {
	switch {
	case u.hintMsg != "":
		fmt.Fprintf(sb, "%s\r\n", u.hintMsg)
	case u.board.Solved():
		fmt.Fprintf(sb, "Solved in %d moves, %d pushes. Enter: next level\r\n", u.board.Moves(), u.board.Pushes())
	default:
		fmt.Fprintf(sb, "Level %d/%d  moves %d  pushes %d\r\n",
			u.level, u.srcOrDefault().Count(), u.board.Moves(), u.board.Pushes())
	}
	for r, row := range u.board.Rows() {
		if u.hintAt != nil && r == u.hintAt.Row {
			row = row[:u.hintAt.Col] + "H" + row[u.hintAt.Col+1:]
		}
		fmt.Fprintf(sb, "%s\r\n", row)
	}
	sb.WriteString("arrows/WASD move  u undo  r restart  Esc list  q quit  h hint")
}

// winsize returns the terminal size in rows and cols, for drawing; it falls
// back to 24x80 when the size is unknown.
func winsize() (int, int) {
	ws := struct{ rows, cols, x, y uint16 }{}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stdin.Fd(),
		uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if errno != 0 || ws.rows == 0 || ws.cols == 0 {
		return 24, 80
	}
	return int(ws.rows), int(ws.cols)
}
