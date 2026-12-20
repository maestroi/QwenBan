// Package tui is the raw-mode alternate-screen terminal UI: level
// list and play screen. It uses internal/game only through the Game
// values produced by the loader callback.
package tui

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/openloop/qwenban/internal/game"
)

type keyKind int

const (
	keyRune keyKind = iota
	keyUp
	keyDown
	keyLeft
	keyRight
	keyEnter
	keyEsc
	keyCtrlC
)

type key struct {
	kind keyKind
	r    rune
}

// Run starts the UI. start is a level number (1-100) to begin on
// directly, or 0 for the level list. load builds a game for a level.
func Run(start int, load func(int) (*game.Game, error)) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("interactive mode needs a terminal")
	}
	var cur *game.Game
	curLevel := start
	if start != 0 {
		g, err := load(start)
		if err != nil {
			return err
		}
		cur = g
	}
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("cannot set raw mode: %w", err)
	}
	// Restore the terminal exactly as found on every exit path.
	defer func() {
		fmt.Fprint(os.Stdout, "\x1b[?25h\x1b[?1049l")
		_ = term.Restore(int(os.Stdin.Fd()), oldState)
	}()
	fmt.Fprint(os.Stdout, "\x1b[?1049h\x1b[?25l")

	keys := make(chan key, 16)
	go readKeys(keys)

	resize := make(chan os.Signal, 4)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(resize)

	inPlay := start != 0
	selection := 1
	if start != 0 {
		selection = start
	}
	draw := func() error {
		w, h, err := term.GetSize(int(os.Stdout.Fd()))
		if err != nil {
			w, h = 80, 24
		}
		var lines []string
		if inPlay {
			lines = append(lines, cur.Rows()...)
			moves, pushes := cur.Counts()
			if cur.Solved() {
				lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", moves, pushes))
			} else {
				lines = append(lines, fmt.Sprintf("Level %d/100  moves %d  pushes %d", curLevel, moves, pushes))
			}
			lines = append(lines, "arrows/WASD move  u undo  r restart  Esc list  q quit")
		} else {
			visible := h - 3
			if visible < 1 {
				visible = 1
			}
			if visible > 100 {
				visible = 100
			}
			startIdx := selection - 1
			if startIdx > 100-visible {
				startIdx = 100 - visible
			}
			if startIdx < 0 {
				startIdx = 0
			}
			// Keep the selection visible.
			if selection-1 < startIdx {
				startIdx = selection - 1
			}
			if selection-1 >= startIdx+visible {
				startIdx = selection - visible
			}
			if startIdx < 0 {
				startIdx = 0
			}
			lines = append(lines, "qwenban", "Select a level (1-100)")
			for n := startIdx + 1; n <= startIdx+visible && n <= 100; n++ {
				mark := "  "
				if n == selection {
					mark = "> "
				}
				lines = append(lines, fmt.Sprintf("%sLevel %d", mark, n))
			}
			lines = append(lines, "arrows/W S move  Enter start  q/Esc quit")
			_ = w
		}
		var b strings.Builder
		b.WriteString("\x1b[H")
		for i, line := range lines {
			if i > 0 {
				b.WriteString("\r\n")
			}
			b.WriteString(line)
			b.WriteString("\x1b[K")
		}
		b.WriteString("\x1b[J")
		fmt.Fprint(os.Stdout, b.String())
		return nil
	}
	if err := draw(); err != nil {
		return err
	}

	for {
		select {
		case <-resize:
			_ = draw()
		case k := <-keys:
			if k.kind == keyCtrlC {
				return nil
			}
			if inPlay {
				quit, err := handlePlay(k, &cur, &curLevel, &selection, &inPlay, load, draw)
				if err != nil {
					return err
				}
				if quit {
					return nil
				}
			} else {
				quit, err := handleList(k, &cur, &curLevel, &selection, &inPlay, load, draw)
				if err != nil {
					return err
				}
				if quit {
					return nil
				}
			}
		}
	}
}

// handlePlay returns (quit, error). It redraws after state changes.
func handlePlay(k key, cur **game.Game, curLevel *int, selection *int, inPlay *bool, load func(int) (*game.Game, error), draw func() error) (bool, error) {
	g := *cur
	switch k.kind {
	case keyEsc:
		*inPlay = false
		*selection = *curLevel
		return false, draw()
	case keyEnter:
		if !g.Solved() {
			return false, nil
		}
		if *curLevel >= 100 {
			*inPlay = false
			*selection = 1
			return false, draw()
		}
		next, err := load(*curLevel + 1)
		if err != nil {
			return false, err
		}
		*curLevel++
		*cur = next
		return false, draw()
	case keyUp:
		g.Move(game.Up)
		return false, draw()
	case keyDown:
		g.Move(game.Down)
		return false, draw()
	case keyLeft:
		g.Move(game.Left)
		return false, draw()
	case keyRight:
		g.Move(game.Right)
		return false, draw()
	case keyRune:
		switch k.r {
		case 'q', 'Q':
			return true, nil
		case 'w', 'W':
			g.Move(game.Up)
			return false, draw()
		case 's', 'S':
			g.Move(game.Down)
			return false, draw()
		case 'a', 'A':
			g.Move(game.Left)
			return false, draw()
		case 'd', 'D':
			g.Move(game.Right)
			return false, draw()
		case 'u', 'U':
			g.Undo()
			return false, draw()
		case 'r', 'R':
			g.Restart()
			return false, draw()
		}
		return false, nil
	}
	return false, nil
}

// handleList returns (quit, error).
func handleList(k key, cur **game.Game, curLevel *int, selection *int, inPlay *bool, load func(int) (*game.Game, error), draw func() error) (bool, error) {
	switch k.kind {
	case keyEsc:
		return true, nil
	case keyUp:
		if *selection > 1 {
			*selection--
		}
		return false, draw()
	case keyDown:
		if *selection < 100 {
			*selection++
		}
		return false, draw()
	case keyEnter:
		g, err := load(*selection)
		if err != nil {
			return false, err
		}
		*cur = g
		*curLevel = *selection
		*inPlay = true
		return false, draw()
	case keyRune:
		switch k.r {
		case 'q', 'Q':
			return true, nil
		case 'w', 'W':
			if *selection > 1 {
				*selection--
			}
			return false, draw()
		case 's', 'S':
			if *selection < 100 {
				*selection++
			}
			return false, draw()
		}
		return false, nil
	}
	return false, nil
}

// readKeys parses stdin into keys until the channel is abandoned.
// Input is read in chunks so arrow-key escape sequences (ESC [ A)
// arrive together and are not mistaken for a lone Esc.
func readKeys(out chan<- key) {
	buf := make([]byte, 32)
	for {
		n, err := os.Stdin.Read(buf)
		if n > 0 {
			for i := 0; i < n; {
				b := buf[i]
				switch {
				case b == 0x1b:
					if i+1 >= n {
						out <- key{kind: keyEsc}
						i++
						continue
					}
					if buf[i+1] == '[' || buf[i+1] == 'O' {
						// Consume until the final byte (0x40-0x7e).
						j := i + 2
						for j < n && !(buf[j] >= 0x40 && buf[j] <= 0x7e) {
							j++
						}
						if j < n {
							switch buf[j] {
							case 'A':
								out <- key{kind: keyUp}
							case 'B':
								out <- key{kind: keyDown}
							case 'C':
								out <- key{kind: keyRight}
							case 'D':
								out <- key{kind: keyLeft}
							}
							j++
						}
						i = j
						continue
					}
					// Alt+key or other two-byte sequence: ignore.
					i += 2
				case b == '\r' || b == '\n':
					out <- key{kind: keyEnter}
					i++
				case b == 0x03:
					out <- key{kind: keyCtrlC}
					i++
				case b < 0x20 || b == 0x7f:
					i++
				default:
					r, size := utf8.DecodeRune(buf[i:n])
					if r == utf8.RuneError && size == 1 {
						i++
						continue
					}
					out <- key{kind: keyRune, r: r}
					i += size
				}
			}
		}
		if err != nil {
			return
		}
	}
}
