package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

// Key actions the TUI loop understands.
const (
	actNone = iota
	actUp
	actDown
	actLeft
	actRight
	actOpen
	actQuit
	actBack
	actUndo
	actRestart
	actHint
)

const listRowsMax = 30 // most level rows shown at once

// listTopFor returns the first level number of a window of `rows` level rows
// that shows sel (sel centered, clamped so the window stays inside 1..100).
func listTopFor(sel, rows int) int {
	top := sel - rows/2
	if top < 1 {
		top = 1
	}
	last := 100 - rows + 1
	if top > last {
		top = last
	}
	return top
}

// listFrameHeight renders the level list to fit the screen: header, height-2
// level rows ("> " marks the selection, the window keeps sel on screen),
// footer — exactly `height` rows for height >= 3, so nothing scrolls off a
// short terminal (a fixed 30-row window froze on a 20-row screen). Pure so
// tests can pin it.
func listFrameHeight(sel, height int) []string {
	rows := height - 2 // header + footer
	if rows > listRowsMax {
		rows = listRowsMax
	}
	if rows < 1 {
		rows = 1
	}
	top := listTopFor(sel, rows)
	f := make([]string, 0, rows+2)
	f = append(f, "Levels 1-100")
	for i := 0; i < rows; i++ {
		marker := "  "
		if top+i == sel {
			marker = "> "
		}
		f = append(f, fmt.Sprintf("%s%3d", marker, top+i))
	}
	f = append(f, "Up/Down W/S: move  Enter: open  q/Esc: quit")
	return f
}

// listFrame renders the full 32-row list (header + 30 level rows + footer).
// The screen path uses listFrameHeight, which fits the terminal height.
func listFrame(sel int) []string {
	return listFrameHeight(sel, listRowsMax+2)
}

// playKeyLegend is GOAL.md's key legend, shown on the play screen the way the
// list screen shows its keys (a footer line under the status).
const playKeyLegend = "arrows/WASD move  u undo  r restart  Esc list  q quit"

// playFrame renders the board, status line and GOAL's key legend. Pure so
// tests can pin it.
// hintState is the h-hint the play screen shows: the box to push next (row/col
// from 1) with its direction, or dead when the position cannot be solved any
// more. nil = no hint shown.
type hintState struct {
	row, col int
	dir      Direction
	dead     bool
}

// playFrameFor renders the board (marking the hinted box `X`), the status line
// and GOAL's key legend; with a hint the status names the push, or the dead
// message when the position cannot be solved any more.
func playFrameFor(g *Game, h *hintState) []string {
	rows := g.Rows()
	if h != nil && !h.dead {
		if h.row >= 1 && h.row <= len(rows) && h.col >= 1 && h.col <= len(rows[h.row-1]) {
			r := []rune(rows[h.row-1])
			if r[h.col-1] == '$' || r[h.col-1] == '*' {
				r[h.col-1] = 'X'
				rows[h.row-1] = string(r)
			}
		}
	}
	f := make([]string, 0, len(rows)+3)
	f = append(f, rows...)
	f = append(f, "")
	switch {
	case g.Solved():
		f = append(f, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", g.Moves, g.Pushes))
	case h != nil && h.dead:
		f = append(f, "no solution from here: u undo, r restart")
	case h != nil:
		f = append(f, fmt.Sprintf("hint: push the box at row %d, column %d %s", h.row, h.col, h.dir))
	default:
		f = append(f, fmt.Sprintf("Level %d/100  moves %d  pushes %d", g.Level, g.Moves, g.Pushes))
	}
	f = append(f, playKeyLegend)
	return f
}

func playFrame(g *Game) []string {
	return playFrameFor(g, nil)
}

// parseKey consumes the first key from b and returns its action and the number
// of bytes consumed. WASD and ESC [ A/B/C/D map to up/down/left/right; 'u' and
// 'r' are undo/restart (M6); a lone ESC is actBack (quit from the list, back to
// the list from a level).
func parseKey(b []byte) (int, int) {
	if len(b) == 0 {
		return actNone, 0
	}
	switch b[0] {
	case 'q':
		return actQuit, 1
	case 'w':
		return actUp, 1
	case 's':
		return actDown, 1
	case 'a':
		return actLeft, 1
	case 'd':
		return actRight, 1
	case 'u':
		return actUndo, 1
	case 'r':
		return actRestart, 1
	case 'h':
		return actHint, 1
	case '\r', '\n':
		return actOpen, 1
	case '\x1b':
		if len(b) >= 3 && b[1] == '[' {
			switch b[2] {
			case 'A':
				return actUp, 3
			case 'B':
				return actDown, 3
			case 'C':
				return actRight, 3
			case 'D':
				return actLeft, 3
			}
		}
		return actBack, 1
	}
	return actNone, 1
}

// nextLevelAfterSolved returns a fresh game for the level after level, or nil
// after level 100 (Enter then returns to the list, per GOAL.md).
func nextLevelAfterSolved(level int) *Game {
	if level >= 100 {
		return nil
	}
	return newBuiltInGame(level + 1)
}

// newBuiltInGame builds the built-in level game for n and stamps its number
// into Game.Level (the status line and next-level logic read it).
func newBuiltInGame(n int) *Game {
	text, err := Level(n)
	if err != nil {
		return nil
	}
	g, err := NewGame(text)
	if err != nil {
		return nil
	}
	g.Level = n
	return g
}

// playEnterTarget returns the game Enter switches to in play mode: the next
// level when the level is solved (nil after level 100 = back to the list), or
// g itself when unsolved — "Enter: next level" is the hint on the solved line.
func playEnterTarget(g *Game) *Game {
	if !g.Solved() {
		return g
	}
	return nextLevelAfterSolved(g.Level)
}

// playDir maps a parsed action to a board direction; ok is false for actions
// that are not moves (none, open, quit, back).
func playDir(act int) (Direction, bool) {
	switch act {
	case actUp:
		return DirUp, true
	case actDown:
		return DirDown, true
	case actLeft:
		return DirLeft, true
	case actRight:
		return DirRight, true
	}
	return DirLeft, false
}

// listMove applies an up/down action to the selection, clamped to 1..100.
func listMove(act, sel int) int {
	switch act {
	case actUp:
		sel--
	case actDown:
		sel++
	}
	if sel < 1 {
		sel = 1
	}
	if sel > 100 {
		sel = 100
	}
	return sel
}

// enterSeq switches to the alternate screen, hides the cursor and clears the
// screen once — the only full-screen clear of a session. exitSeq shows the
// cursor and leaves the alternate screen; neither is written again after entry.
const (
	enterSeq = "\x1b[?1049h\x1b[?25l\x1b[2J"
	exitSeq  = "\x1b[?25h\x1b[?1049l"
)

// redrawBytes paints frame in place: cursor home, every line followed by
// erase-to-end-of-line and CR/LF (no trailing newline, so a frame reaching the
// bottom row cannot scroll). No \e[2J — later draws overwrite, never clear
// (GOAL: "redrawn in place ... not scrolled").
func redrawBytes(f []string) []byte {
	out := make([]byte, 0, 64)
	out = append(out, '\x1b', '[', 'H')
	for i, line := range f {
		out = append(out, line...)
		out = append(out, '\x1b', '[', 'K')
		if i < len(f)-1 {
			out = append(out, '\r', '\n')
		}
	}
	return out
}

// screenFrame pads frame with blank rows up to height rows so a short screen
// (the 13-row play frame) erases the taller screen it overwrites (the 32-row
// list) in place: every screen owns the whole screen, no ghost list numbers or
// legend survive under the board. Frames at least as tall as the screen pass
// through unchanged.
func screenFrame(f []string, height int) []string {
	if len(f) >= height {
		return f
	}
	out := make([]string, height)
	copy(out, f)
	return out
}

// draw paints frame on the alternate screen in place, no scroll.
func draw(f []string) {
	os.Stdout.Write(redrawBytes(f))
}

// startGame returns the game a TUI start level opens with: nil for list mode
// (0), or a fresh game for levels 1..100 — direct start (M8). Invalid levels
// give NewGame's one-line error.
func startGame(startLevel int) (*Game, error) {
	if startLevel == 0 {
		return nil, nil
	}
	text, err := Level(startLevel)
	if err != nil {
		return nil, err
	}
	g, err := NewGame(text)
	if err != nil {
		return nil, err
	}
	g.Level = startLevel
	return g, nil
}

// pumpKeys forwards stdin reads to out as events (each read copied, so events
// never alias the reader buffer) and closes out on EOF or error.
func pumpKeys(r io.Reader, out chan []byte) {
	buf := make([]byte, 16)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			b := make([]byte, n)
			copy(b, buf[:n])
			out <- b
		}
		if err != nil {
			close(out)
			return
		}
	}
}

// eventLoop draws the current screen (list when game is nil, else the board),
// padded to the terminal height so each screen erases the rows below it in
// place, then waits for a key or a terminal resize; a resize redraws in place
// (M8). Each stdin read is drained key by key (parseKey's consumed count) so
// every complete sequence in a batched read applies before the next draw. sel
// is the list selection and game the open level. It returns on quit (q, or Esc
// from the list) or stdin EOF; a NewGame error propagates.
func eventLoop(sel int, game *Game, keys <-chan []byte, resized <-chan struct{}, height int, draw func(f []string)) error {
	var hint *hintState // h-hint state, cleared on every state change (M7)
	for {
		if game == nil {
			draw(screenFrame(listFrameHeight(sel, height), height))
		} else {
			draw(screenFrame(playFrameFor(game, hint), height))
		}
		select {
		case b, ok := <-keys:
			if !ok {
				return nil // EOF: treat as quit
			}
			// Drain: one stdin read can hold several complete key
			// sequences (fast input, arrow auto-repeat); apply every one
			// by parseKey's consumed count before the next draw, so no
			// key is dropped (pre-fix: only the first sequence applied).
			for len(b) > 0 {
				act, n := parseKey(b)
				b = b[n:]
				switch {
				case game == nil:
					switch act {
					case actUp, actDown:
						sel = listMove(act, sel)
					case actOpen:
						g := newBuiltInGame(sel)
						if g == nil {
							return fmt.Errorf("level %d: cannot open", sel)
						}
						game = g
					case actQuit, actBack:
						return nil
					}
				default:
					switch act {
					case actQuit:
						return nil
					case actOpen:
						game = playEnterTarget(game) // solved: next level (nil = list)
						hint = nil
					case actBack:
						game = nil // Esc returns to the level list
						hint = nil
					case actUndo:
						game.Undo()
						hint = nil
					case actRestart:
						game.Restart()
						hint = nil
					case actHint:
						if !game.Solved() {
							if row, col, dir, ok := Hint(game); ok {
								hint = &hintState{row: row, col: col, dir: dir}
							} else {
								hint = &hintState{dead: true}
							}
						}
					default:
						if d, ok := playDir(act); ok {
							game.Move(d)
							hint = nil
						}
					}
				}
			}
		case <-resized:
			// Terminal resized: loop back and redraw the screen in place.
		}
	}
}

// RunTUI runs the terminal frontend. startLevel 0 opens the level list; 1..100
// opens that level directly (M8). q quits, Esc returns from a level to the
// list, and a terminal resize redraws the screen in place. The terminal is
// restored exactly on every exit path (cursor shown, alt screen left, termios
// back).
func RunTUI(startLevel int) error {
	if startLevel < 0 || startLevel > 100 {
		return fmt.Errorf("invalid level %d: want 1-100", startLevel)
	}
	game, err := startGame(startLevel)
	if err != nil {
		return err
	}
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return errors.New("qwenban: stdin is not a terminal")
	}
	os.Stdout.Write([]byte(enterSeq)) // alt screen, hide cursor, clear once
	defer func() {
		os.Stdout.Write([]byte(exitSeq)) // show cursor, leave alt screen
		term.Restore(fd, oldState)
	}()

	sel := startLevel
	if sel == 0 { // list mode defaults to level 1 selected
		sel = 1
	}
	// Screen height for in-place erasure below each frame (the play screen
	// owns the whole screen); a size query failure falls back to 24 rows.
	height := 24
	if _, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && h > 0 {
		height = h
	}

	// Keys are read on their own goroutine so a resize signal can wake the
	// loop; pending SIGWINCHes coalesce into one redraw.
	keys := make(chan []byte, 16)
	go pumpKeys(os.Stdin, keys)
	resized := make(chan struct{}, 1)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGWINCH)
	defer signal.Stop(sig)
	go func() {
		for range sig {
			select {
			case resized <- struct{}{}:
			default:
			}
		}
	}()

	return eventLoop(sel, game, keys, resized, height, draw)
}
