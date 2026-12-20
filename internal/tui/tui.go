// Package tui is the terminal front end: alternate screen, raw mode, keys,
// the level list and play screens, resize redraw and restoring the terminal
// on exit.
package tui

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

const (
	totalLevels = 100
	escDelay    = 60 * time.Millisecond
)

type screenMode int

const (
	modeList screenMode = iota
	modePlay
)

type keyKind int

const (
	kNone keyKind = iota
	kByte
	kUp
	kDown
	kLeft
	kRight
	kEnter
	kEsc
)

type app struct {
	in, out  *os.File
	mode     screenMode
	selected int
	level    int
	state    *game.State
}

// Run drives the terminal UI. start is 0 for the level list, or 1..100 to
// open that level directly.
func Run(start int, in, out *os.File) error {
	if start < 0 || start > totalLevels {
		return fmt.Errorf("level %d out of range: must be 1 to %d", start, totalLevels)
	}
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("standard input is not a terminal (use --headless)")
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("cannot switch terminal to raw mode: %v", err)
	}
	defer term.Restore(fd, old)
	defer func() {
		// Leave the alternate screen and show the cursor again.
		io.WriteString(out, "\x1b[?25h\x1b[?1049l")
	}()

	io.WriteString(out, "\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H")

	a := &app{in: in, out: out, selected: 1, level: 1, mode: modeList}
	if start > 0 {
		a.startLevel(start)
	}
	a.draw()

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	termCh := make(chan os.Signal, 1)
	signal.Notify(termCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(termCh)

	bytesCh := make(chan byte, 64)
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := in.Read(buf)
			for i := 0; i < n; i++ {
				bytesCh <- buf[i]
			}
			if err != nil {
				close(bytesCh)
				return
			}
		}
	}()

	const (
		psNormal = iota
		psEsc
		psSeq
	)
	parseState := psNormal
	var seqStart byte
	var escTimer <-chan time.Time

	// handle applies one key to the app; it reports true when the user quits.
	handle := func(k keyKind, b byte) bool {
		if k == kByte && b == 0x03 { // Ctrl+C
			return true
		}
		if a.mode == modeList {
			switch k {
			case kUp:
				if a.selected > 1 {
					a.selected--
				}
			case kDown:
				if a.selected < totalLevels {
					a.selected++
				}
			case kEnter:
				a.startLevel(a.selected)
			case kEsc:
				return true
			case kByte:
				switch lower(b) {
				case 'w', 'k':
					if a.selected > 1 {
						a.selected--
					}
				case 's', 'j':
					if a.selected < totalLevels {
						a.selected++
					}
				case 'q':
					return true
				}
			}
			return false
		}

		if a.state == nil {
			a.mode = modeList
			return false
		}
		switch k {
		case kUp:
			a.state.Move('u')
		case kDown:
			a.state.Move('d')
		case kLeft:
			a.state.Move('l')
		case kRight:
			a.state.Move('r')
		case kEsc:
			a.backToList()
		case kEnter:
			if a.state.Solved() {
				if a.level >= totalLevels {
					a.backToList()
				} else {
					a.startLevel(a.level + 1)
				}
			}
		case kByte:
			switch lower(b) {
			case 'w':
				a.state.Move('u')
			case 's':
				a.state.Move('d')
			case 'a':
				a.state.Move('l')
			case 'd':
				a.state.Move('r')
			case 'u':
				a.state.Undo()
			case 'r':
				a.state.Restart()
			case 'q':
				return true
			}
		}
		return false
	}

	var pending []byte
	// feed processes one byte read from the terminal, including escape
	// sequences for the arrow keys. It reports true when the user quits.
	feed := func(b byte) bool {
		pending = append(pending[:0], b)
		for len(pending) > 0 {
			c := pending[0]
			pending = pending[1:]
			switch parseState {
			case psNormal:
				switch c {
				case 0x1b:
					parseState = psEsc
					escTimer = time.After(escDelay)
					return false
				case '\r', '\n':
					if handle(kEnter, 0) {
						return true
					}
					a.draw()
				default:
					if handle(kByte, c) {
						return true
					}
					a.draw()
				}
			case psEsc:
				if c == '[' || c == 'O' {
					seqStart = c
					parseState = psSeq
					escTimer = time.After(escDelay)
					return false
				}
				// Esc followed directly by another key.
				parseState = psNormal
				escTimer = nil
				if handle(kEsc, 0) {
					return true
				}
				a.draw()
				pending = append([]byte{c}, pending...)
			case psSeq:
				if seqStart == 'O' {
					parseState = psNormal
					escTimer = nil
					if kk := arrowKey(c); kk != kNone {
						if handle(kk, 0) {
							return true
						}
						a.draw()
					}
					continue
				}
				switch {
				case c == 'A' || c == 'B' || c == 'C' || c == 'D':
					parseState = psNormal
					escTimer = nil
					if handle(arrowKey(c), 0) {
						return true
					}
					a.draw()
				case c == '~':
					parseState = psNormal
					escTimer = nil
				case (c >= '0' && c <= '9') || c == ';':
					escTimer = time.After(escDelay)
					return false
				default:
					parseState = psNormal
					escTimer = nil
				}
			}
		}
		return false
	}

loop:
	for {
		select {
		case b, ok := <-bytesCh:
			if !ok {
				break loop
			}
			if feed(b) {
				break loop
			}
		case <-escTimer:
			escTimer = nil
			switch parseState {
			case psEsc:
				parseState = psNormal
				if handle(kEsc, 0) {
					break loop
				}
				a.draw()
			case psSeq:
				parseState = psNormal
			}
		case <-winch:
			a.draw()
		case <-termCh:
			break loop
		}
	}
	return nil
}

func arrowKey(c byte) keyKind {
	switch c {
	case 'A':
		return kUp
	case 'B':
		return kDown
	case 'C':
		return kRight
	case 'D':
		return kLeft
	}
	return kNone
}

func lower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func (a *app) startLevel(n int) {
	lvl, err := levels.Get(n)
	if err != nil {
		return
	}
	a.level = n
	a.state = game.New(lvl)
	a.mode = modePlay
}

func (a *app) backToList() {
	a.selected = a.level
	a.state = nil
	a.mode = modeList
}

func (a *app) size() (int, int) {
	w, h, err := term.GetSize(int(a.out.Fd()))
	if err != nil || w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}

func (a *app) draw() {
	_, height := a.size()
	var b strings.Builder
	b.WriteString("\x1b[H\x1b[2J")
	if a.mode == modeList {
		a.drawList(&b, height)
	} else {
		a.drawPlay(&b)
	}
	io.WriteString(a.out, b.String())
}

func (a *app) drawList(b *strings.Builder, height int) {
	if height < 1 {
		height = 1
	}
	cols := (totalLevels + height - 1) / height
	if cols < 1 {
		cols = 1
	}
	perCol := (totalLevels + cols - 1) / cols

	for row := 0; row < perCol; row++ {
		first := true
		for col := 0; col < cols; col++ {
			n := col*perCol + row + 1
			if n > totalLevels {
				continue
			}
			if !first {
				b.WriteString("  ")
			}
			first = false
			mark := byte(' ')
			if n == a.selected {
				mark = '>'
			}
			fmt.Fprintf(b, "%c %3d", mark, n)
		}
		b.WriteString("\r\n")
	}
}

func (a *app) drawPlay(b *strings.Builder) {
	rows := a.state.Rows()
	for _, row := range rows {
		b.WriteString(row)
		b.WriteString("\r\n")
	}
	moves, pushes := a.state.Stats()
	fmt.Fprintf(b, "Level %d/%d  moves %d  pushes %d  arrows/WASD move  u undo  r restart  Esc list  q quit\r\n",
		a.level, totalLevels, moves, pushes)
	if a.state.Solved() {
		fmt.Fprintf(b, "Solved in %d moves, %d pushes. Enter: next level\r\n", moves, pushes)
	}
}
