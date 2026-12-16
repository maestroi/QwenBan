package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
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
	seqReverse    = "\x1b[7m"
	seqNormal     = "\x1b[0m"
)

// levelSet is a playable set of levels: the built-in Boxoban levels or the
// levels of one level file. progKey names where its progress is kept.
type levelSet struct {
	title   string
	levels  [][]string
	progKey string
}

// ui holds the interactive state: which screen is shown (level 0 = the
// list), the selected list entry and the board being played.
type ui struct {
	in       io.Reader
	out      io.Writer
	set      *levelSet
	prog     *progress
	level    int // 0 = level list, 1..len(levels) = playing that level
	sel      int // 0-based selected list entry
	board    *Board
	carry    []byte // incomplete escape sequence from the last read
	hint     string // hint status line, "" when no hint is shown
	hintCell int    // cell of the box to push next, -1 when unmarked
}

// RunUI shows the built-in level list, or starts level start (1..100)
// directly when start > 0. It always restores the terminal on the way out.
func RunUI(start int) error {
	levels := make([][]string, 0, 100)
	for n := 1; n <= 100; n++ {
		rows, err := Level(n)
		if err != nil {
			return err
		}
		levels = append(levels, rows)
	}
	set := &levelSet{title: "qwenban — Boxoban levels", levels: levels, progKey: "builtin"}
	return runUI(set, start)
}

// RunUIFile plays the levels of one level file: the list is titled by the
// file name and the levels are numbered from 1.
func RunUIFile(levels [][]string, path string) error {
	set := &levelSet{
		title:   "qwenban — " + filepath.Base(path),
		levels:  levels,
		progKey: progressKey(path),
	}
	return runUI(set, 0)
}

func runUI(set *levelSet, start int) error {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	out := os.Stdout
	u := &ui{in: os.Stdin, out: out, set: set, prog: loadProgress(set.progKey), hintCell: -1}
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
	u.clearHint()
	if n == 0 {
		return nil
	}
	rows := u.set.levels[n-1]
	board, err := NewBoard(rows)
	if err != nil {
		return err
	}
	u.board = board
	return nil
}

// clearHint drops the hint line and its board mark.
func (u *ui) clearHint() {
	u.hint = ""
	u.hintCell = -1
}

// rememberProgress stores the result of a solved level when it is a new
// best, and saves the progress file when it changed.
func (u *ui) rememberProgress() {
	if u.board == nil || !u.board.Solved() {
		return
	}
	if u.prog.record(u.level, u.board.Moves()) {
		u.prog.save(u.set.progKey)
	}
}

// showHint solves the position from here and marks the box to push next;
// a position that cannot be solved says so.
func (u *ui) showHint() {
	_, pushes, ok := SolveBoard(u.board)
	if !ok {
		u.hint = "no solution from here: u undo, r restart"
		u.hintCell = -1
		return
	}
	if len(pushes) == 0 {
		u.clearHint() // already solved: nothing to hint
		return
	}
	p := pushes[0]
	r, c := p.box/u.board.cols, p.box%u.board.cols
	u.hint = fmt.Sprintf("hint: push the box at row %d, column %d %s", r+1, c+1, dirWord(p.dir))
	u.hintCell = p.box
}

func dirWord(d Dir) string {
	switch d {
	case DirLeft:
		return "left"
	case DirUp:
		return "up"
	case DirRight:
		return "right"
	case DirDown:
		return "down"
	}
	return "?"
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
					u.clearHint()
					u.board.Move(d)
					u.rememberProgress()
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
			u.clearHint()
			u.board.Move(DirUp)
			u.rememberProgress()
		case 's', 'S':
			u.clearHint()
			u.board.Move(DirDown)
			u.rememberProgress()
		case 'a', 'A':
			u.clearHint()
			u.board.Move(DirLeft)
			u.rememberProgress()
		case 'd', 'D':
			u.clearHint()
			u.board.Move(DirRight)
			u.rememberProgress()
		case 'h', 'H':
			u.showHint()
		case 'u', 'U':
			u.clearHint()
			u.board.Undo()
			u.rememberProgress()
		case 'r', 'R':
			u.clearHint()
			u.board.Reset()
		case 'q', 'Q':
			return true, nil
		case '\r', '\n':
			if u.board.Solved() {
				next := u.level + 1
				if next > len(u.set.levels) {
					next = 0 // after the last level, back to the list
					u.sel = len(u.set.levels) - 1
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
	if u.sel > len(u.set.levels)-1 {
		u.sel = len(u.set.levels) - 1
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
// Solved levels are marked with their best result.
func (u *ui) listLines() []string {
	_, h := u.size()
	total := len(u.set.levels)
	avail := h - 2 // header and hint line
	if avail < 1 {
		avail = 1
	}
	if avail > total {
		avail = total
	}
	start := u.sel - avail/2
	if start < 0 {
		start = 0
	}
	if start > total-avail {
		start = total - avail
	}
	lines := []string{u.set.title}
	for n := start + 1; n <= start+avail; n++ {
		mark := "  "
		if n-1 == u.sel {
			mark = "> "
		}
		line := fmt.Sprintf("%s%3d/%d", mark, n, total)
		if best := u.prog.best(n); best > 0 {
			line += fmt.Sprintf(" ✓ best %d moves", best)
		}
		lines = append(lines, line)
	}
	lines = append(lines, "arrows/W-S select   Enter play   q quit")
	return lines
}

// playLines draws the board, the status line and the key hints. The box to
// push next, when a hint is shown, is marked in reverse video.
func (u *ui) playLines() []string {
	lines := append([]string(nil), u.board.Draw()...)
	if u.hintCell >= 0 {
		r, c := u.hintCell/u.board.cols, u.hintCell%u.board.cols
		if r < len(lines) && c < len(lines[r]) {
			lines[r] = lines[r][:c] + seqReverse + lines[r][c:c+1] + seqNormal + lines[r][c+1:]
		}
	}
	status := fmt.Sprintf("Level %d/%d  moves %d  pushes %d", u.level, len(u.set.levels), u.board.Moves(), u.board.Pushes())
	switch {
	case u.board.Solved():
		status = fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", u.board.Moves(), u.board.Pushes())
	case u.hint != "":
		status = u.hint
	}
	lines = append(lines, "", status, "arrows/WASD move  h hint  u undo  r restart  Esc list  q quit")
	return lines
}
