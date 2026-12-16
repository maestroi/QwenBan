// Package tui draws qwenban in a terminal: the level list, the board with its
// status line, keyboard input, hints and redraw on resize. It drives the
// sokoban engine over a level set (the built-in puzzles or a level file) and
// records solved levels in the progress store; no game logic lives here.
package tui

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"qwenban/internal/levelset"
	"qwenban/internal/progress"
	"qwenban/internal/sokoban"
	"qwenban/internal/solver"
)

const legend = "arrows/WASD move  h hint  u undo  r restart  Esc list  q quit"

type mode int

const (
	modeList mode = iota
	modePlay
)

// hint marks the box the solver would push next, and the direction of that
// push.
type hint struct {
	box sokoban.Pos
	dir sokoban.Dir
}

// session is one run of the UI.
type session struct {
	set     *levelset.Set
	store   *progress.Store
	best    map[int]progress.Result
	m       mode
	sel     int
	level   int
	g       *sokoban.Game
	hint    *hint
	noSol   bool  // the position cannot be solved from here
	hintErr error // the hint solver failed unexpectedly
	rec     bool  // the current level's result is recorded
}

// Run starts the terminal UI over a level set. startLevel 0 opens the level
// list; 1..len(set.Levels) starts that level directly. It returns nil when
// the person quits, with the terminal left exactly as it was (cursor shown,
// screen restored).
func Run(set *levelset.Set, startLevel int) error {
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

	s := &session{set: set, m: modeList}
	// Progress is best-effort: without a store the game plays on, unmarked.
	if st, err := progress.Default(); err == nil {
		s.store = st
	}
	s.best = s.store.Load(set.ID)
	if startLevel >= 1 && startLevel <= len(set.Levels) {
		s.level = startLevel
		s.sel = startLevel - 1
		ng, err := sokoban.NewLevel(set.Levels[startLevel-1])
		if err != nil {
			return err
		}
		s.g = ng
		s.m = modePlay
	}

	draw := func() {
		_, h, _ := term.GetSize(int(out.Fd()))
		if h <= 0 {
			h = 24
		}
		var b strings.Builder
		if s.m == modePlay {
			renderPlay(&b, s)
		} else {
			renderList(&b, s, h)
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
			quit, err := handle(k, s)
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
// quit.
func handle(k key, s *session) (quit bool, err error) {
	if s.m == modeList {
		switch k {
		case keyUp:
			if s.sel > 0 {
				s.sel--
			}
		case keyDown:
			if s.sel < len(s.set.Levels)-1 {
				s.sel++
			}
		case keyEnter:
			ng, err := sokoban.NewLevel(s.set.Levels[s.sel])
			if err != nil {
				return false, err
			}
			s.level = s.sel + 1
			s.g = ng
			s.rec = false
			s.clearHint()
			s.m = modePlay
		case keyQuit, keyEsc:
			return true, nil
		}
		return false, nil
	}
	switch k {
	case keyQuit:
		return true, nil
	case keyEsc:
		s.m = modeList
		s.clearHint()
	case keyUndo:
		s.g.Undo()
		s.clearHint()
	case keyRestart:
		s.g.Restart()
		s.clearHint()
	case keyHint:
		if !s.g.Solved() {
			s.computeHint()
		}
	case keyEnter:
		if s.g.Solved() {
			if s.level >= len(s.set.Levels) {
				s.m = modeList
				s.sel = len(s.set.Levels) - 1
			} else {
				s.level++
				ng, err := sokoban.NewLevel(s.set.Levels[s.level-1])
				if err != nil {
					return false, err
				}
				s.g = ng
				s.rec = false
				s.clearHint()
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
		s.g.Move(d)
		s.clearHint()
		s.recordIfSolved()
	}
	return false, nil
}

func (s *session) clearHint() {
	s.hint, s.noSol, s.hintErr = nil, false, nil
}

// computeHint solves the position and marks the next push, or reports that
// the position cannot be solved from here.
func (s *session) computeHint() {
	steps, err := solver.Solve(s.g.Board())
	if err != nil {
		if errors.Is(err, solver.ErrNoSolution) {
			s.hint, s.noSol, s.hintErr = nil, true, nil
		} else {
			s.hint, s.noSol, s.hintErr = nil, false, err
		}
		return
	}
	s.noSol, s.hintErr = false, nil
	for _, st := range steps {
		if st.Push {
			s.hint = &hint{box: st.Box, dir: st.Dir}
			return
		}
	}
	s.hint = nil // already solved: nothing to push
}

// recordIfSolved keeps the level's best result the first time it is solved.
func (s *session) recordIfSolved() {
	if !s.g.Solved() || s.rec {
		return
	}
	s.rec = true
	r := progress.Result{Moves: s.g.Moves(), Pushes: s.g.Pushes()}
	if err := s.store.Record(s.set.ID, s.level, r); err == nil {
		if cur, ok := s.best[s.level]; !ok || r.Better(cur) {
			s.best[s.level] = r
		}
	}
}

// renderList draws the level list: the set's levels in a window around the
// selection, marked with ">", solved ones with ✓ and their best result.
func renderList(b *strings.Builder, s *session, h int) {
	fmt.Fprintf(b, "qwenban - %s\n\n", s.set.Name)
	total := len(s.set.Levels)
	pageSize := h - 4 // title, blank line, blank line, footer
	if pageSize < 1 {
		pageSize = 1
	}
	start := s.sel - pageSize/2
	if start < 0 {
		start = 0
	}
	// Only scroll down when the list actually overflows the page; for a small
	// file (total < pageSize) max would be negative and start with it would
	// draw phantom levels above 1.
	if max := total - pageSize; max > 0 && start > max {
		start = max
	}
	for i := start; i < total && i < start+pageSize; i++ {
		mark := " "
		if i == s.sel {
			mark = ">"
		}
		line := fmt.Sprintf("%s %3d", mark, i+1)
		if best, ok := s.best[i+1]; ok {
			line += fmt.Sprintf("  ✓ best %d moves", best.Moves)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	fmt.Fprint(b, "\nEnter play   arrows/W/S move   q quit\n")
}

// renderPlay draws the board with its status line and the key legend; while a
// hint is up the status line names the push and the board marks its box.
func renderPlay(b *strings.Builder, s *session) {
	g := s.g
	switch {
	case g.Solved():
		fmt.Fprintf(b, "Solved in %d moves, %d pushes. Enter: next level\n", g.Moves(), g.Pushes())
	case s.noSol:
		b.WriteString("no solution from here: u undo, r restart\n")
	case s.hintErr != nil:
		fmt.Fprintf(b, "hint failed: %v\n", s.hintErr)
	case s.hint != nil:
		fmt.Fprintf(b, "hint: push the box at row %d, column %d %s\n",
			s.hint.box.R+1, s.hint.box.C+1, dirWord(s.hint.dir))
	default:
		fmt.Fprintf(b, "Level %d/%d  moves %d  pushes %d\n", s.level, len(s.set.Levels), g.Moves(), g.Pushes())
	}
	b.WriteString("\n")
	rows := g.Rows()
	if s.hint != nil {
		r := s.hint.box.R
		if r < len(rows) {
			row := []byte(rows[r])
			if s.hint.box.C < len(row) {
				row[s.hint.box.C] = '&' // the box the hint pushes
			}
			rows[r] = string(row)
		}
	}
	for _, r := range rows {
		b.WriteString(r)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(legend)
	b.WriteString("\n")
}

func dirWord(d sokoban.Dir) string {
	switch d {
	case sokoban.Up:
		return "up"
	case sokoban.Down:
		return "down"
	case sokoban.Left:
		return "left"
	}
	return "right"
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
	keyHint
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
	case 'h':
		return keyHint, 1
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
