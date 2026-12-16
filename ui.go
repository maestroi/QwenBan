package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"
)

// Terminal UI: level list and level screens on the alternate screen, raw
// mode, redraw on SIGWINCH. This is the only file that imports golang.org/x/term.

const (
	modeList  = 0 // level selection
	modeLevel = 1 // playing a level
)

type ui struct {
	out    *os.File
	fd     int
	mode   int
	level  int // current level number (meaningless in list mode)
	game   *Game
	sel    int            // selected list entry, 0..numLevels-1
	keys   chan []byte    // key chunks from the reader goroutine
	redraw chan os.Signal // SIGWINCH notifications
	draws  int            // frames drawn; the first one clears the screen
	full   bool           // set by a resize: this frame clears again
}

// RunUI plays the game. startLevel 0 opens the level list; any other value
// starts that level directly (qwenban --level N).
func RunUI(startLevel int) error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return fmt.Errorf("no terminal: run qwenban in a terminal, or use --headless")
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("terminal: %w", err)
	}
	u := &ui{
		out:    os.Stdout,
		fd:     fd,
		mode:   modeList,
		keys:   make(chan []byte, 64),
		redraw: make(chan os.Signal, 1),
	}
	if startLevel >= 1 {
		if err := u.startLevel(startLevel); err != nil {
			return err
		}
	}

	// Resize handling: SIGWINCH just asks for a redraw on the next pass.
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)
	go func() {
		for s := range winch {
			u.redraw <- s
		}
	}()

	// Key reader: whatever the terminal sends in one read stays one chunk, so
	// arrow-key escape sequences arrive intact.
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				u.keys <- append([]byte(nil), buf[:n]...)
			}
			if err != nil {
				close(u.keys)
				return
			}
		}
	}()

	// Alternate screen while playing; on the way out the terminal is left
	// exactly as it was: cursor shown, screen restored, raw mode off.
	fmt.Fprint(u.out, "\x1b[?1049h\x1b[?25l")
	defer fmt.Fprint(u.out, "\x1b[?25h\x1b[?1049l")
	defer term.Restore(u.fd, old)

	for {
		u.draw()
		select {
		case chunk, ok := <-u.keys:
			if !ok {
				return nil // stdin closed
			}
			if u.handle(chunk) {
				return nil
			}
		case <-u.redraw:
			u.full = true // a resize redraws the whole screen, then in place
		}
	}
}

func (u *ui) startLevel(n int) error {
	rows, err := LevelRows(n)
	if err != nil {
		return err
	}
	g, err := NewGame(rows)
	if err != nil {
		return fmt.Errorf("level %d: %w", n, err)
	}
	u.mode, u.level, u.game = modeLevel, n, g
	u.sel = n - 1
	return nil
}

// handle feeds one key chunk to the game; it reports whether to quit.
func (u *ui) handle(chunk []byte) bool {
	for i := 0; i < len(chunk); i++ {
		c := chunk[i]
		if c == 0x1b {
			// Escape, or the start of an arrow-key sequence.
			if i+2 < len(chunk) && chunk[i+1] == '[' {
				switch chunk[i+2] {
				case 'A':
					u.press(0, -1)
				case 'B':
					u.press(0, 1)
				case 'C':
					u.press(1, 0)
				case 'D':
					u.press(-1, 0)
				}
				i += 2
				continue
			}
			// Lone ESC: from a level back to the list, from the list quit.
			if u.mode == modeLevel {
				u.mode = modeList
				continue
			}
			return true
		}
		switch c {
		case 'w', 'W':
			u.press(0, -1)
		case 's', 'S':
			u.press(0, 1)
		case 'a', 'A':
			u.press(-1, 0)
		case 'd', 'D':
			u.press(1, 0)
		case 'u', 'U':
			if u.mode == modeLevel {
				u.game.Undo()
			}
		case 'r', 'R':
			if u.mode == modeLevel {
				u.game.Restart()
			}
		case 'q', 'Q':
			return true
		case '\r', '\n':
			if u.mode == modeList {
				if err := u.startLevel(u.sel + 1); err != nil {
					return true
				}
			} else if u.game.Solved() {
				// Next level; after level 100, back to the list.
				if u.level >= numLevels {
					u.mode = modeList
				} else if err := u.startLevel(u.level + 1); err != nil {
					return true
				}
			}
		}
	}
	return false
}

// press is a direction key: it moves the list selection or the player.
func (u *ui) press(dx, dy int) {
	if u.mode == modeList {
		switch {
		case dy < 0 && u.sel > 0:
			u.sel--
		case dy > 0 && u.sel < numLevels-1:
			u.sel++
		}
		return
	}
	if u.game.Solved() {
		return // level done: Enter (next), u, r, Esc and q still work
	}
	u.game.Move(dx, dy)
}

func (u *ui) draw() {
	var lines []string
	if u.mode == modeList {
		lines = u.listLines()
	} else {
		lines = u.levelLines()
	}
	// Raw mode turned off OPOST, so newlines must carry the cursor to column
	// zero themselves. The screen is cleared only on entry (and after a
	// resize); every other frame redraws in place — each line erases the rest
	// of itself with \e[K and the area below the last line with \e[J — so
	// nothing scrolls and no frame blanks the screen (GOAL: "redrawn in
	// place … not scrolled"; per-frame clears flicker, over SSH they can
	// blank it). No trailing newline: a frame exactly as tall as the screen
	// would otherwise scroll and lose its first line.
	var b strings.Builder
	b.WriteString("\x1b[H")
	if u.draws == 0 || u.full {
		b.WriteString("\x1b[2J")
	}
	u.draws++
	u.full = false
	for i, ln := range lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(ln)
		b.WriteString("\x1b[K")
	}
	b.WriteString("\x1b[J\x1b[H")
	fmt.Fprint(u.out, b.String())
}

func (u *ui) listLines() []string {
	_, height, err := term.GetSize(u.fd)
	if err != nil || height < 8 {
		height = 24
	}
	visible := height - 4 // title, blank, list, blank, hint line
	if visible < 1 {
		visible = 1
	}
	start := u.sel - visible/2
	if start < 0 {
		start = 0
	}
	if start > numLevels-visible {
		start = numLevels - visible
		if start < 0 {
			start = 0
		}
	}
	lines := []string{"qwenban - Sokoban, Boxoban levels 1-100", ""}
	for n := start + 1; n <= start+visible && n <= numLevels; n++ {
		line := fmt.Sprintf("%3d", n)
		if n-1 == u.sel {
			line = "> " + "\x1b[7m" + line + "\x1b[0m"
		} else {
			line = "  " + line
		}
		lines = append(lines, line)
	}
	return append(lines, "", "up/down or w/s select  Enter play  q/Esc quit")
}

func (u *ui) levelLines() []string {
	lines := u.game.Render()
	lines = append(lines, "")
	if u.game.Solved() {
		lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", u.game.Moves(), u.game.Pushes()))
	} else {
		lines = append(lines, fmt.Sprintf("Level %d/%d  moves %d  pushes %d", u.level, numLevels, u.game.Moves(), u.game.Pushes()))
	}
	return append(lines, "arrows/WASD move  u undo  r restart  Esc list  q quit")
}
