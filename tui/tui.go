// Package tui draws and drives qwenban in a terminal: the level list,
// the board with its status line, the hint key, raw mode, the alternate
// screen and redraws on resize. All game rules live in qwenban/game;
// the hint search in qwenban/solver; progress in qwenban/progress.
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
	"qwenban/progress"
	"qwenban/solver"
)

const keyLine = "arrows/WASD move  u undo  r restart  Esc list  q quit  h hint"
const listKeyLine = "up/down/W/S move  Enter start  q quit"

// dirWords names the directions in hint lines.
var dirWords = [4]string{"up", "down", "left", "right"}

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
	kHint
	kOther
)

type action int

const (
	actionQuit  action = iota
	actionStart        // from the list: play the selected level
	actionList         // from a level: back to the list
	actionNext         // from a solved level: the next level
)

// source is where the levels come from: the built-in set or one file,
// with the progress store that belongs to it (nil: no keeping).
type source struct {
	count int
	title string
	get   func(n int) (game.Level, error)
	prog  *progress.Store
}

// hint is what the h key found: the box to push next (or the dead
// position line when the level cannot be solved from here).
type hint struct {
	box  int      // the box cell to push, -1 when none is marked
	dir  game.Dir // the push direction
	dead bool     // no solution from the current position
}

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
	return run(source{
		count: levels.Count,
		title: "qwenban — Boxoban levels 1-100",
		get:   levels.Get,
		prog:  openBuiltInProgress(),
	}, startLevel)
}

// RunFile plays the levels of one file, titled by its name. startLevel
// 0 opens the list; 1-len(lvs) opens that level directly.
func RunFile(lvs []game.Level, title string, prog *progress.Store, startLevel int) error {
	return run(source{
		count: len(lvs),
		title: title,
		get: func(n int) (game.Level, error) {
			if n < 1 || n > len(lvs) {
				return game.Level{}, fmt.Errorf("level %d out of range 1-%d", n, len(lvs))
			}
			return lvs[n-1], nil
		},
		prog: prog,
	}, startLevel)
}

// openBuiltInProgress loads the progress of the built-in set; when the
// store cannot be opened the game still plays, without marks.
func openBuiltInProgress() *progress.Store {
	prog, err := progress.Open("boxoban000")
	if err != nil {
		return nil
	}
	return prog
}

// run is the game loop over one source.
func run(src source, startLevel int) error {
	if startLevel < 0 || startLevel > src.count {
		return fmt.Errorf("level %d out of range 1-%d", startLevel, src.count)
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
			act, s := a.runList(src, sel, keys, resize)
			sel = s
			if act == actionQuit {
				return nil
			}
			list = false
			continue
		}
		act, n := a.runLevel(src, sel, keys, resize)
		sel = n
		switch act {
		case actionQuit:
			return nil
		case actionList:
			list = true
		case actionNext:
			if n > src.count {
				list = true
				sel = src.count
			}
		}
	}
}

// runList shows the levels around the selection and returns the action
// and the selection.
func (a *app) runList(src source, sel int, keys <-chan []byte, resize <-chan os.Signal) (action, int) {
	a.drawList(src, sel)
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
			a.drawList(src, sel)
		case kDown:
			if sel < src.count {
				sel++
			}
			a.drawList(src, sel)
		}
	}
}

// runLevel plays one level and returns the action and the level to go to.
func (a *app) runLevel(src source, n int, keys <-chan []byte, resize <-chan os.Signal) (action, int) {
	if n < 1 || n > src.count {
		return actionQuit, n
	}
	lv, err := src.get(n)
	if err != nil {
		return actionQuit, n
	}
	st := game.NewState(lv)
	h := hint{box: -1}
	wasSolved := false
	a.drawLevel(src, lv, n, st, h)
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
			h = hint{box: -1}
			a.drawLevel(src, lv, n, st, h)
		case kRestart:
			st = game.NewState(lv)
			wasSolved = false
			h = hint{box: -1}
			a.drawLevel(src, lv, n, st, h)
		case kUp:
			a.move(src, lv, n, st, &h, &wasSolved, game.Up)
		case kDown:
			a.move(src, lv, n, st, &h, &wasSolved, game.Down)
		case kLeft:
			a.move(src, lv, n, st, &h, &wasSolved, game.Left)
		case kRight:
			a.move(src, lv, n, st, &h, &wasSolved, game.Right)
		case kHint:
			if !st.Solved() {
				box, dir, ok := solver.FirstPush(lv, st.Boxes(), st.Player())
				if ok {
					h = hint{box: box, dir: dir}
				} else {
					h = hint{box: -1, dead: true}
				}
			}
			a.drawLevel(src, lv, n, st, h)
		case kResize:
			a.drawLevel(src, lv, n, st, h)
		}
	}
}

// move makes one move, clears the hint and records the progress when
// the move solved the level.
func (a *app) move(src source, lv game.Level, n int, st *game.State, h *hint, wasSolved *bool, d game.Dir) {
	st.Move(d) // a blocked move changes nothing
	*h = hint{box: -1}
	if st.Solved() && !*wasSolved {
		*wasSolved = true
		if src.prog != nil && src.prog.Record(n, progress.Best{Moves: st.Moves(), Pushes: st.Pushes()}) {
			_ = src.prog.Save()
		}
	}
	a.drawLevel(src, lv, n, st, *h)
}

// drawList redraws the level list around the selection, marking the
// solved levels with their best result.
func (a *app) drawList(src source, sel int) {
	const win = 15
	start := sel - win/2
	if start < 1 {
		start = 1
	}
	if start > src.count-win+1 {
		start = src.count - win + 1
	}
	if start < 1 {
		start = 1
	}
	lines := []string{"", src.title, listKeyLine, ""}
	for i := start; i < start+win && i <= src.count; i++ {
		mark := "  "
		if i == sel {
			mark = "> "
		}
		line := fmt.Sprintf("%s%3d", mark, i)
		if src.prog != nil {
			if best, ok := src.prog.Best(i); ok {
				line += fmt.Sprintf("  ✓  best %d moves", best.Moves)
			}
		}
		lines = append(lines, line)
	}
	a.frame(lines)
}

// drawLevel redraws the board with its status and key lines; the hinted
// box is marked H on the board and named in the status line.
func (a *app) drawLevel(src source, lv game.Level, n int, st *game.State, h hint) {
	rows := st.Rows()
	if h.box >= 0 {
		y, x := h.box/lv.W, h.box%lv.W
		r := []byte(rows[y])
		r[x] = 'H'
		rows[y] = string(r)
	}
	status := fmt.Sprintf("Level %d/%d  moves %d  pushes %d", n, src.count, st.Moves(), st.Pushes())
	switch {
	case st.Solved():
		status = fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", st.Moves(), st.Pushes())
	case h.dead:
		status = "no solution from here: u undo, r restart"
	case h.box >= 0:
		row, col := h.box/lv.W+1, h.box%lv.W+1
		status = fmt.Sprintf("hint: push the box at row %d, column %d %s", row, col, dirWords[h.dir])
	}
	lines := []string{""}
	lines = append(lines, rows...)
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
		case 'h', 'H':
			events = append(events, kHint)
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
