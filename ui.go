package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"
)

// Terminal control sequences: alternate screen so the user's screen comes
// back untouched, cursor hidden while playing, full repaint on resize.
const (
	seqEnterAlt   = "\x1b[?1049h"
	seqExitAlt    = "\x1b[?1049l"
	seqHideCursor = "\x1b[?25l"
	seqShowCursor = "\x1b[?25h"
	seqRepaint    = "\x1b[2J\x1b[H"
	seqClearDown  = "\x1b[0J"
)

// ui holds the interactive state: which screen is shown (level 0 = the
// list), the selected list entry and the board being played.
type ui struct {
	in    io.Reader
	out   io.Writer
	level int // 0 = level list, 1..100 = playing that level
	sel   int // 0-based selected list entry
	board *Board
	carry []byte // incomplete escape sequence from the last read
}

// RunUI shows the level list, or starts level start (1..100) directly when
// start > 0. It always restores the terminal on the way out.
func RunUI(start int) error {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	out := os.Stdout
	u := &ui{in: os.Stdin, out: out}
	if start > 0 {
		u.level = start
		u.sel = start - 1
	}
	fmt.Fprint(out, seqEnterAlt+seqHideCursor)
	defer func() {
		fmt.Fprint(out, seqShowCursor+seqExitAlt)
		term.Restore(fd, oldState)
	}()

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	keys := make(chan []byte, 64)
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := u.in.Read(buf)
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

	if err := u.enterLevel(u.level); err != nil {
		return err
	}
	u.draw()
	for {
		select {
		case <-winch:
			u.draw() // a person resized the terminal: redraw in place
		case b, ok := <-keys:
			if !ok {
				return nil
			}
			quit, err := u.handle(b)
			if err != nil {
				return err
			}
			if quit {
				return nil
			}
			u.draw()
		}
	}
}

// enterLevel prepares the board for level n (0 = the list).
func (u *ui) enterLevel(n int) error {
	u.level = n
	u.board = nil
	if n == 0 {
		return nil
	}
	rows, err := Level(n)
	if err != nil {
		return err
	}
	board, err := NewBoard(rows)
	if err != nil {
		return err
	}
	u.board = board
	return nil
}

// handle feeds one read of raw bytes into the UI. It reports whether the
// user quit and any error from changing level.
func (u *ui) handle(b []byte) (bool, error) {
	b = append(u.carry, b...)
	u.carry = nil
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c == 0x1b {
			// An arrow key arrives as ESC [ X; keep the remainder if the
			// read stopped mid-sequence.
			if i+1 < len(b) && b[i+1] == '[' {
				if i+2 >= len(b) {
					u.carry = []byte{0x1b, '['}
					return false, nil
				}
				var d Dir
				switch b[i+2] {
				case 'A':
					d = DirUp
				case 'B':
					d = DirDown
				case 'C':
					d = DirRight
				case 'D':
					d = DirLeft
				default:
					i += 2
					continue
				}
				i += 2
				if u.level == 0 {
					if d == DirUp {
						u.moveSel(-1)
					} else if d == DirDown {
						u.moveSel(1)
					}
				} else {
					u.board.Move(d)
				}
				continue
			}
			// A lone ESC (nothing after it in this read) is the Esc key:
			// back to the list from a level, quit from the list.
			if u.level != 0 {
				if err := u.enterLevel(0); err != nil {
					return false, err
				}
			} else {
				return true, nil
			}
			continue
		}
		if u.level == 0 {
			switch c {
			case 'w', 'W':
				u.moveSel(-1)
			case 's', 'S':
				u.moveSel(1)
			case '\r', '\n':
				if err := u.enterLevel(u.sel + 1); err != nil {
					return false, err
				}
			case 'q', 'Q':
				return true, nil
			}
			continue
		}
		switch c {
		case 'w', 'W':
			u.board.Move(DirUp)
		case 's', 'S':
			u.board.Move(DirDown)
		case 'a', 'A':
			u.board.Move(DirLeft)
		case 'd', 'D':
			u.board.Move(DirRight)
		case 'u', 'U':
			u.board.Undo()
		case 'r', 'R':
			u.board.Reset()
		case 'q', 'Q':
			return true, nil
		case '\r', '\n':
			if u.board.Solved() {
				next := u.level + 1
				if next > 100 {
					next = 0 // after level 100, back to the list
					u.sel = 99
				}
				if err := u.enterLevel(next); err != nil {
					return false, err
				}
			}
		}
	}
	return false, nil
}

func (u *ui) moveSel(delta int) {
	u.sel += delta
	if u.sel < 0 {
		u.sel = 0
	}
	if u.sel > 99 {
		u.sel = 99
	}
}

// size returns the terminal size, falling back to 80x24 when it cannot be
// determined (input is not a terminal).
func (u *ui) size() (w, h int) {
	w, h, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil || w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}

// draw repaints the whole screen in place: list or level.
func (u *ui) draw() {
	var lines []string
	if u.level == 0 {
		lines = u.listLines()
	} else {
		lines = u.playLines()
	}
	var sb strings.Builder
	sb.WriteString(seqRepaint)
	sb.WriteString(strings.Join(lines, "\r\n"))
	sb.WriteString(seqClearDown)
	fmt.Fprint(u.out, sb.String())
}

// listLines draws the level list, scrolled so the selection stays visible.
func (u *ui) listLines() []string {
	_, h := u.size()
	avail := h - 2 // header and hint line
	if avail < 1 {
		avail = 1
	}
	if avail > 100 {
		avail = 100
	}
	start := u.sel - avail/2
	if start < 0 {
		start = 0
	}
	if start > 100-avail {
		start = 100 - avail
	}
	lines := []string{"qwenban — Boxoban levels"}
	for n := start + 1; n <= start+avail; n++ {
		mark := "  "
		if n-1 == u.sel {
			mark = "> "
		}
		lines = append(lines, fmt.Sprintf("%s%3d/100", mark, n))
	}
	lines = append(lines, "arrows/W-S select   Enter play   q quit")
	return lines
}

// playLines draws the board, the status line and the key hints.
func (u *ui) playLines() []string {
	lines := append([]string(nil), u.board.Draw()...)
	status := fmt.Sprintf("Level %d/100  moves %d  pushes %d", u.level, u.board.Moves(), u.board.Pushes())
	if u.board.Solved() {
		status = fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", u.board.Moves(), u.board.Pushes())
	}
	lines = append(lines, "", status, "arrows/WASD move  u undo  r restart  Esc list  q quit")
	return lines
}
