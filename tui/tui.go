// Package tui draws and drives qwenban in a terminal: the level list,
// the board with its status line, raw mode, the alternate screen and
// redraws on resize. All game rules live in qwenban/game.
package tui

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"

	"qwenban/game"
	"qwenban/levels"
)

const keyLine = "arrows/WASD move  u undo  r restart  Esc list  q quit"
const listKeyLine = "up/down/W/S move  Enter start  q quit"

// keyEvent is one decoded key press.
type keyEvent int

const (
	kResize keyEvent = iota // the terminal was resized
	kUp
	kDown
	kLeft
	kRight
	kEnter
	kEsc
	kQuit
	kUndo
	kRestart
	kOther
)

type action int

const (
	actionQuit  action = iota
	actionStart        // from the list: play the selected level
	actionList         // from a level: back to the list
	actionNext         // from a solved level: the next level
)

type app struct {
	out      *os.File
	oldState *term.State
	pending  []byte // bytes of an incomplete escape sequence
	queue    []keyEvent
}

// Run plays the built-in levels. startLevel 0 opens the level list;
// 1-levels.Count opens that level directly. It returns when the user
// quits, having restored the terminal exactly as it was found.
func Run(startLevel int) error {
	if startLevel < 0 || startLevel > levels.Count {
		return fmt.Errorf("level %d out of range 1-%d", startLevel, levels.Count)
	}
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("needs a terminal: %w", err)
	}
	a := &app{out: os.Stdout, oldState: old}
	defer a.restore()
	a.write("\x1b[?1049h\x1b[?25l\x1b[2J")

	resize := make(chan os.Signal, 1)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(resize)

	keys := make(chan []byte, 8)
	done := make(chan struct{})
	defer close(done)
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				select {
				case keys <- append([]byte(nil), buf[:n]...):
				case <-done:
					return
				}
			}
			if err != nil {
				close(keys)
				return
			}
		}
	}()

	sel := startLevel // 1-based selected level; the list opens on level 1
	if sel == 0 {
		sel = 1
	}
	list := startLevel == 0
	for {
		if list {
			act, s := a.runList(sel, keys, resize)
			sel = s
			if act == actionQuit {
				return nil
			}
			list = false
			continue
		}
		act, n := a.runLevel(sel, keys, resize)
		sel = n
		switch act {
		case actionQuit:
			return nil
		case actionList:
			list = true
		case actionNext:
			if n > levels.Count {
				list = true
				sel = levels.Count
			}
		}
	}
}

// runList shows the levels around the selection and returns the action
// and the selection.
func (a *app) runList(sel int, keys <-chan []byte, resize <-chan os.Signal) (action, int) {
	a.drawList(sel)
	for {
		ev, ok := a.nextEvent(keys, resize)
		if !ok {
			return actionQuit, sel
		}
		switch ev {
		case kQuit, kEsc:
			return actionQuit, sel
		case kEnter:
			return actionStart, sel
		case kUp, kResize:
			if ev == kUp && sel > 1 {
				sel--
			}
			a.drawList(sel)
		case kDown:
			if sel < levels.Count {
				sel++
			}
			a.drawList(sel)
		}
	}
}

// runLevel plays one level and returns the action and the level to go to.
func (a *app) runLevel(n int, keys <-chan []byte, resize <-chan os.Signal) (action, int) {
	if n < 1 || n > levels.Count {
		return actionQuit, n
	}
	lv, err := levels.Get(n)
	if err != nil {
		return actionQuit, n
	}
	st := game.NewState(lv)
	a.drawLevel(n, st)
	for {
		ev, ok := a.nextEvent(keys, resize)
		if !ok {
			return actionQuit, n
		}
		switch ev {
		case kQuit:
			return actionQuit, n
		case kEsc:
			return actionList, n
		case kEnter:
			if st.Solved() {
				return actionNext, n + 1
			}
		case kUndo:
			st.Undo()
			a.drawLevel(n, st)
		case kRestart:
			st = game.NewState(lv)
			a.drawLevel(n, st)
		case kUp:
			a.move(n, st, game.Up)
		case kDown:
			a.move(n, st, game.Down)
		case kLeft:
			a.move(n, st, game.Left)
		case kRight:
			a.move(n, st, game.Right)
		case kResize:
			a.drawLevel(n, st)
		}
	}
}

// move makes one move and redraws.
func (a *app) move(n int, st *game.State, d game.Dir) {
	st.Move(d) // a blocked move changes nothing
	a.drawLevel(n, st)
}

// drawList redraws the level list around the selection.
func (a *app) drawList(sel int) {
	const win = 15
	start := sel - win/2
	if start < 1 {
		start = 1
	}
	if start > levels.Count-win+1 {
		start = levels.Count - win + 1
	}
	lines := []string{"", "qwenban — Boxoban levels 1-100", listKeyLine, ""}
	for i := start; i < start+win && i <= levels.Count; i++ {
		mark := "  "
		if i == sel {
			mark = "> "
		}
		lines = append(lines, fmt.Sprintf("%s%3d", mark, i))
	}
	a.frame(lines)
}

// drawLevel redraws the board with its status and key lines.
func (a *app) drawLevel(n int, st *game.State) {
	status := fmt.Sprintf("Level %d/%d  moves %d  pushes %d", n, levels.Count, st.Moves(), st.Pushes())
	if st.Solved() {
		status = fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", st.Moves(), st.Pushes())
	}
	lines := []string{""}
	lines = append(lines, st.Rows()...)
	lines = append(lines, "", status, keyLine)
	a.frame(lines)
}

// frame writes lines in place from the home position, without scrolling.
func (a *app) frame(lines []string) {
	var b strings.Builder
	b.WriteString("\x1b[H")
	for i, l := range lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(l)
		b.WriteString("\x1b[K")
	}
	b.WriteString("\x1b[J")
	a.write(b.String())
}

func (a *app) write(s string) {
	_, _ = a.out.WriteString(s)
}

// restore leaves the terminal exactly as it was found: screen restored,
// cursor shown, cooked mode back.
func (a *app) restore() {
	a.write("\x1b[?25h\x1b[?1049l")
	_ = term.Restore(int(os.Stdin.Fd()), a.oldState)
}

// nextEvent returns the next key event, feeding chunks and pending bytes
// into the queue; it returns false when stdin is gone.
func (a *app) nextEvent(keys <-chan []byte, resize <-chan os.Signal) (keyEvent, bool) {
	for len(a.queue) == 0 {
		select {
		case <-resize:
			return kResize, true
		case chunk, ok := <-keys:
			if !ok {
				return 0, false
			}
			evs, rest := parseChunk(a.pending, chunk)
			a.pending = rest
			a.queue = append(a.queue, evs...)
		}
	}
	ev := a.queue[0]
	a.queue = a.queue[1:]
	return ev, true
}

// parseChunk decodes as many whole keys as it can from pending+chunk and
// returns the leftovers of an incomplete escape sequence.
func parseChunk(pending, chunk []byte) ([]keyEvent, []byte) {
	var events []keyEvent
	b := append(pending, chunk...)
	for len(b) > 0 {
		if b[0] == 0x1b {
			if len(b) == 1 {
				// A lone ESC byte is the Esc key; tmux delivers
				// sequences as single reads, so nothing follows.
				events = append(events, kEsc)
				b = b[:0]
				break
			}
			if b[1] == '[' {
				if len(b) < 3 {
					break // incomplete sequence, wait for more bytes
				}
				switch b[2] {
				case 'A':
					events = append(events, kUp)
				case 'B':
					events = append(events, kDown)
				case 'C':
					events = append(events, kRight)
				case 'D':
					events = append(events, kLeft)
				default:
					events = append(events, kOther)
				}
				b = b[3:]
				continue
			}
			events = append(events, kEsc)
			b = b[1:]
			continue
		}
		switch b[0] {
		case '\r', '\n':
			events = append(events, kEnter)
		case 'q', 'Q':
			events = append(events, kQuit)
		case 'u', 'U':
			events = append(events, kUndo)
		case 'r', 'R':
			events = append(events, kRestart)
		case 'w', 'W':
			events = append(events, kUp)
		case 's', 'S':
			events = append(events, kDown)
		case 'a', 'A':
			events = append(events, kLeft)
		case 'd', 'D':
			events = append(events, kRight)
		default:
			events = append(events, kOther)
		}
		b = b[1:]
	}
	return events, b
}
