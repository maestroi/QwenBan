package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/term"

	"qwenban/levels"
	"qwenban/sokoban"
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
	keyEsc  // lone Esc: quits from the list, goes to the list from a level
	keyQuit // q from anywhere
)

// ui holds the terminal state: which view is shown, the selection in the
// list, and the board in play.
type ui struct {
	sel   int // 0-based selected level in the list
	level int // 1-based level being played, 0 = list
	board *sokoban.Board
	keys  chan byte // bytes read from stdin by a goroutine
	out   *bufio.Writer
}

// runUI plays the game in the terminal. startLevel 0 opens the level list;
// 1..100 starts that level directly. It restores the terminal (screen,
// cursor, raw mode) before returning, however it ends.
func runUI(startLevel int) error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return fmt.Errorf("not a terminal; use --headless --level N --moves ... to play scripted")
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("raw mode: %w", err)
	}
	u := &ui{keys: make(chan byte, 256), out: bufio.NewWriter(os.Stdout)}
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
			if u.sel < levels.Count()-1 {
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
		u.board.Move(sokoban.Up)
	case keyDown:
		u.board.Move(sokoban.Down)
	case keyLeft:
		u.board.Move(sokoban.Left)
	case keyRight:
		u.board.Move(sokoban.Right)
	case keyUndo:
		u.board.Undo() // works after solved too
	case keyRestart:
		u.board.Restart()
	case keyEnter:
		if u.board.Solved() { // next level; after 100, back to the list
			if u.level >= levels.Count() {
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

// startLevel loads level n (1-based) into play.
func (u *ui) startLevel(n int) error {
	rows, err := levels.Level(n)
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

// drawList shows levels 1..100 with the selection, a window around it.
func (u *ui) drawList(sb *strings.Builder) {
	h, _ := winsize()
	window := h - 4 // title, blank, blank, hint line
	if window < 1 {
		window = 1
	}
	total := levels.Count()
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
	fmt.Fprintf(sb, "qwenban - levels 1-%d (Boxoban)\r\n\r\n", total)
	for n := start + 1; n <= start+window && n <= total; n++ {
		mark := "  "
		if n-1 == u.sel {
			mark = "> "
		}
		fmt.Fprintf(sb, "%s%3d\r\n", mark, n)
	}
	sb.WriteString("\r\nup/down or W/S select  Enter play  q or Esc quit")
}

// drawLevel shows the board, the status line and the key line.
func (u *ui) drawLevel(sb *strings.Builder) {
	if u.board.Solved() {
		fmt.Fprintf(sb, "Solved in %d moves, %d pushes. Enter: next level\r\n", u.board.Moves(), u.board.Pushes())
	} else {
		fmt.Fprintf(sb, "Level %d/100  moves %d  pushes %d\r\n", u.level, u.board.Moves(), u.board.Pushes())
	}
	for _, row := range u.board.Rows() {
		fmt.Fprintf(sb, "%s\r\n", row)
	}
	sb.WriteString("arrows/WASD move  u undo  r restart  Esc list  q quit")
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
