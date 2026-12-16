// Package ui draws qwenban in a terminal: the level list and the play
// screen, on an alternate screen in raw mode, redrawing on resize.
package ui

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

const (
	altScreenOn  = "\x1b[?1049h"
	altScreenOff = "\x1b[?1049l"
	home         = "\x1b[H"
	clearToEnd   = "\x1b[K"
	clearDown    = "\x1b[J"
)

// key is a decoded input event.
type key int

const (
	keyUp key = iota
	keyDown
	keyLeft
	keyRight
	keyEnter
	keyEsc
	keyUndo
	keyRestart
)

const helpLine = "arrows/WASD move  u undo  r restart  Esc list  q quit"

type app struct {
	out   *os.File
	sel   int // selected level in the list, 1..100
	level int // level being played, 0 = list
	g     *game.Game
	quit  bool
}

// Run starts the game. startLevel <= 0 opens the level list, otherwise the
// game starts on that level. The terminal is left exactly as it was found.
func Run(startLevel int) error {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	out := os.Stdout
	fmt.Fprint(out, altScreenOn)
	defer func() {
		fmt.Fprint(out, altScreenOff)
		term.Restore(fd, old)
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGWINCH)
	defer signal.Stop(sig)

	events := make(chan []byte, 16)
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				chunk := make([]byte, n)
				copy(chunk, buf[:n])
				events <- chunk
			}
			if err != nil {
				close(events)
				return
			}
		}
	}()

	a := &app{out: out, sel: 1}
	if startLevel >= 1 && startLevel <= levels.Count {
		a.start(startLevel)
	}
	a.draw()
	for {
		select {
		case chunk, ok := <-events:
			if !ok {
				return nil
			}
			if a.handle(chunk) {
				return nil
			}
			if a.quit {
				return nil
			}
			a.draw()
		case <-sig:
			a.draw()
		}
	}
}

// start loads level n (1..100) for play.
func (a *app) start(n int) {
	rows, err := levels.Rows(n)
	if err != nil {
		a.level = 0 // fall back to the list
		return
	}
	g, err := game.New(rows)
	if err != nil {
		a.level = 0
		return
	}
	a.g = g
	a.level = n
	a.sel = n
}

// handle decodes one input chunk and acts on it. It returns true when the
// game should quit.
func (a *app) handle(chunk []byte) bool {
	for i := 0; i < len(chunk); i++ {
		c := chunk[i]
		switch {
		case c == 0x1b:
			if i+2 < len(chunk) && (chunk[i+1] == '[' || chunk[i+1] == 'O') {
				switch chunk[i+2] {
				case 'A':
					a.press(keyUp)
				case 'B':
					a.press(keyDown)
				case 'C':
					a.press(keyRight)
				case 'D':
					a.press(keyLeft)
				}
				i += 2
				continue
			}
			a.press(keyEsc)
		case c == '\r' || c == '\n':
			a.press(keyEnter)
		case c == 'q', c == 'Q':
			return true
		case c == 'u', c == 'U':
			a.press(keyUndo)
		case c == 'r', c == 'R':
			a.press(keyRestart)
		case c == 'w', c == 'W':
			a.press(keyUp)
		case c == 's', c == 'S':
			a.press(keyDown)
		case c == 'a', c == 'A':
			a.press(keyLeft)
		case c == 'd', c == 'D':
			a.press(keyRight)
		}
	}
	return false
}

// press applies one key in the current mode.
func (a *app) press(k key) {
	if a.level == 0 { // level list
		switch k {
		case keyUp:
			if a.sel > 1 {
				a.sel--
			}
		case keyDown:
			if a.sel < levels.Count {
				a.sel++
			}
		case keyEnter:
			a.start(a.sel)
		case keyEsc:
			a.quit = true
		}
		return
	}
	// playing a level
	switch k {
	case keyUp:
		a.g.Move(game.Up)
	case keyDown:
		a.g.Move(game.Down)
	case keyLeft:
		a.g.Move(game.Left)
	case keyRight:
		a.g.Move(game.Right)
	case keyUndo:
		a.g.Undo()
	case keyRestart:
		a.g.Restart()
	case keyEsc:
		a.level = 0
	case keyEnter:
		if a.g.Solved() {
			if a.level < levels.Count {
				a.start(a.level + 1)
			} else {
				a.level = 0
			}
		}
	}
}

func (a *app) draw() {
	var b strings.Builder
	b.WriteString(home)
	if a.level == 0 {
		a.drawList(&b)
	} else {
		a.drawPlay(&b)
	}
	b.WriteString(clearDown)
	fmt.Fprint(a.out, b.String())
}

func (a *app) line(b *strings.Builder, s string) {
	b.WriteString(s)
	b.WriteString(clearToEnd)
	b.WriteString("\r\n")
}

func (a *app) drawList(b *strings.Builder) {
	a.line(b, "qwenban - Sokoban, 100 Boxoban levels")
	a.line(b, "")
	const window = 12
	start := a.sel - 1 - window/2
	if start < 1 {
		start = 1
	}
	if start > levels.Count-window {
		start = levels.Count - window
	}
	for n := start; n < start+window; n++ {
		mark := " "
		if n == a.sel {
			mark = ">"
		}
		a.line(b, fmt.Sprintf("%s %3d", mark, n))
	}
	a.line(b, "")
	a.line(b, "arrows/W-S move  Enter play  q/Esc quit")
}

func (a *app) drawPlay(b *strings.Builder) {
	for _, row := range a.g.Rows() {
		a.line(b, row)
	}
	a.line(b, "")
	if a.g.Solved() {
		a.line(b, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", a.g.Moves(), a.g.Pushes()))
	} else {
		a.line(b, fmt.Sprintf("Level %d/%d  moves %d  pushes %d", a.level, levels.Count, a.g.Moves(), a.g.Pushes()))
	}
	a.line(b, "")
	a.line(b, helpLine)
}
