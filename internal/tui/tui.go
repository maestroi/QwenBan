// Package tui draws qwenban in a terminal: the level list, the board with its
// status line, keyboard input and redraw on resize. It drives the sokoban
// engine over the built-in levels; no game logic lives here.
package tui

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"qwenban/internal/levels"
	"qwenban/internal/sokoban"
)

const legend = "arrows/WASD move  u undo  r restart  Esc list  q quit"

type mode int

const (
	modeList mode = iota
	modePlay
)

// Run starts the terminal UI. startLevel 0 opens the level list; 1..Count
// starts that level directly. It returns nil when the person quits, with the
// terminal left exactly as it was (cursor shown, screen restored).
func Run(startLevel int) error {
	in := int(os.Stdin.Fd())
	if !term.IsTerminal(in) {
		return fmt.Errorf("stdin is not a terminal")
	}
	old, err := term.MakeRaw(in)
	if err != nil {
		return err
	}
	out := os.Stdout
	fmt.Fprint(out, "\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H") // alternate screen, cursor off, cleared, home
	defer func() {
		fmt.Fprint(out, "\x1b[?25h\x1b[?1049l") // cursor shown, screen restored
		term.Restore(in, old)
	}()

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	m := modeList
	sel := 0
	level := 0
	var g *sokoban.Game
	if startLevel >= 1 && startLevel <= levels.Count() {
		level = startLevel
		sel = startLevel - 1
		g, err = sokoban.NewLevel(levels.All()[level-1])
		if err != nil {
			return err
		}
		m = modePlay
	}

	draw := func() {
		_, h, _ := term.GetSize(int(out.Fd()))
		if h <= 0 {
			h = 24
		}
		var b strings.Builder
		if m == modePlay {
			renderPlay(&b, g, level, levels.Count())
		} else {
			renderList(&b, sel, h)
		}
		// Home, erase-and-write every line, clear to end of screen. No
		// trailing newline (a final \r\n past the last row would scroll), and
		// \x1b[2K per line so blank rows still wipe stale characters.
		var frame strings.Builder
		frame.WriteString("\x1b[H")
		lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
		for i, ln := range lines {
			frame.WriteString("\x1b[2K")
			frame.WriteString(ln)
			if i < len(lines)-1 {
				frame.WriteString("\r\n")
			}
		}
		frame.WriteString("\x1b[0J")
		fmt.Fprint(out, frame.String())
	}

	// Keys arrive on their own goroutine so a resize redraws even with no
	// keypress; the pump turns raw bytes into keys (a lone ESC is Esc, an
	// ESC [ letter within a short window is an arrow key).
	kp := newKeyPump()
	keys := make(chan key, 1)
	go func() {
		for {
			k, ok := kp.next()
			if !ok {
				close(keys)
				return
			}
			keys <- k
		}
	}()

	draw()
	for {
		select {
		case <-winch:
			draw() // resized while playing: redraw in place
		case k, ok := <-keys:
			if !ok {
				return nil // stdin closed
			}
			quit, err := handle(k, &m, &sel, &level, &g)
			if err != nil {
				return err
			}
			if quit {
				return nil
			}
			draw()
		}
	}
}

// handle applies one key to the current mode; quit reports whether the person
// quit. It takes pointers so Run's state stays in one place.
func handle(k key, m *mode, sel *int, level *int, g **sokoban.Game) (quit bool, err error) {
	if *m == modeList {
		switch k {
		case keyUp:
			if *sel > 0 {
				*sel--
			}
		case keyDown:
			if *sel < levels.Count()-1 {
				*sel++
			}
		case keyEnter:
			ng, err := sokoban.NewLevel(levels.All()[*sel])
			if err != nil {
				return false, err
			}
			*level = *sel + 1
			*g = ng
			*m = modePlay
		case keyQuit, keyEsc:
			return true, nil
		}
		return false, nil
	}
	switch k {
	case keyQuit:
		return true, nil
	case keyEsc:
		*m = modeList
	case keyUndo:
		(*g).Undo()
	case keyRestart:
		(*g).Restart()
	case keyEnter:
		if (*g).Solved() {
			if *level >= levels.Count() {
				*m = modeList
				*sel = levels.Count() - 1
			} else {
				*level++
				ng, err := sokoban.NewLevel(levels.All()[*level-1])
				if err != nil {
					return false, err
				}
				*g = ng
			}
		}
	default:
		var d sokoban.Dir
		switch k {
		case keyUp:
			d = sokoban.Up
		case keyDown:
			d = sokoban.Down
		case keyLeft:
			d = sokoban.Left
		case keyRight:
			d = sokoban.Right
		default:
			return false, nil
		}
		(*g).Move(d)
	}
	return false, nil
}

// renderList draws the level list: levels 1..100 in a window around the
// selection, marked with ">".
func renderList(b *strings.Builder, sel, h int) {
	fmt.Fprint(b, "qwenban - Boxoban levels 1-100\n\n")
	pageSize := h - 4 // title, blank line, blank line, footer
	if pageSize < 1 {
		pageSize = 1
	}
	start := sel - pageSize/2
	if start < 0 {
		start = 0
	}
	if max := levels.Count() - pageSize; start > max {
		start = max
	}
	for i := start; i < levels.Count() && i < start+pageSize; i++ {
		mark := " "
		if i == sel {
			mark = ">"
		}
		fmt.Fprintf(b, "%s %3d\n", mark, i+1)
	}
	fmt.Fprint(b, "\nEnter play   arrows/W/S move   q quit\n")
}

// renderPlay draws the board with its status line and the key legend.
func renderPlay(b *strings.Builder, g *sokoban.Game, level, total int) {
	if g.Solved() {
		fmt.Fprintf(b, "Solved in %d moves, %d pushes. Enter: next level\n", g.Moves(), g.Pushes())
	} else {
		fmt.Fprintf(b, "Level %d/%d  moves %d  pushes %d\n", level, total, g.Moves(), g.Pushes())
	}
	b.WriteString("\n")
	for _, r := range g.Rows() {
		b.WriteString(r)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(legend)
	b.WriteString("\n")
}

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
	keyEsc
	keyQuit
)

// keyPump reads stdin bytes on a goroutine and turns them into keys.
type keyPump struct {
	chunks chan []byte
	pend   []byte
}

func newKeyPump() *keyPump {
	kp := &keyPump{chunks: make(chan []byte, 64)}
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				c := make([]byte, n)
				copy(c, buf[:n])
				kp.chunks <- c
			}
			if err != nil {
				close(kp.chunks)
				return
			}
		}
	}()
	return kp
}

// next returns the next key press, or false when stdin is closed. A lone ESC
// (nothing follows within a short window) is keyEsc; ESC [ A/B/C/D is an
// arrow key.
func (kp *keyPump) next() (key, bool) {
	for {
		if len(kp.pend) == 0 {
			c, ok := <-kp.chunks
			if !ok {
				return keyNone, false
			}
			kp.pend = c
		}
		if len(kp.pend) == 1 && kp.pend[0] == 0x1b {
			select {
			case c, ok := <-kp.chunks:
				if !ok {
					return keyNone, false
				}
				kp.pend = append(kp.pend, c...)
				continue
			case <-time.After(60 * time.Millisecond):
				kp.pend = kp.pend[:0]
				return keyEsc, true
			}
		}
		k, n := parseKey(kp.pend)
		kp.pend = kp.pend[n:]
		if k != keyNone {
			return k, true
		}
	}
}

// parseKey consumes the first key from b and reports how many bytes it used;
// keyNone means "consumed, ignore".
func parseKey(b []byte) (key, int) {
	if len(b) == 0 {
		return keyNone, 0
	}
	if len(b) >= 3 && b[0] == 0x1b && b[1] == '[' {
		switch b[2] {
		case 'A':
			return keyUp, 3
		case 'B':
			return keyDown, 3
		case 'C':
			return keyRight, 3
		case 'D':
			return keyLeft, 3
		}
		return keyNone, 3 // some other CSI sequence: consume and ignore
	}
	if len(b) >= 2 && b[0] == 0x1b {
		return keyEsc, 2 // ESC followed by a character: treat as Esc
	}
	switch b[0] {
	case 'q':
		return keyQuit, 1
	case 'u':
		return keyUndo, 1
	case 'r':
		return keyRestart, 1
	case 'w':
		return keyUp, 1
	case 's':
		return keyDown, 1
	case 'a':
		return keyLeft, 1
	case 'd':
		return keyRight, 1
	case '\r', '\n':
		return keyEnter, 1
	}
	return keyNone, 1
}
