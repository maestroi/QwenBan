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
	"github.com/openloop/qwenban/internal/progress"
	"github.com/openloop/qwenban/internal/solver"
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

// Config describes one set of levels to play: the built-in 100 or
// a custom level file.
type Config struct {
	Title    string // first line of the level list ("qwenban" or a file name)
	Total    int    // number of levels
	Load     func(int) (*game.Game, error)
	Progress *progress.Store // nil disables progress recording
}

// Run starts the UI for the built-in levels. start is a level
// number (1-100) to begin on directly, or 0 for the level list.
func Run(start int, load func(int) (*game.Game, error)) error {
	return run(Config{Title: "qwenban", Total: 100, Load: load, Progress: progress.Open("builtin")}, start)
}

// RunFile starts the UI for a custom level file: title is the file
// name shown in the list, levels are its parsed rows, and source
// (the absolute path) keys its progress store.
func RunFile(title string, levels [][]string, source string) error {
	load := func(n int) (*game.Game, error) {
		if n < 1 || n > len(levels) {
			return nil, fmt.Errorf("level %d out of range 1-%d", n, len(levels))
		}
		return game.Parse(levels[n-1])
	}
	return run(Config{Title: title, Total: len(levels), Load: load, Progress: progress.Open(source)}, 0)
}

type hintState struct {
	active bool
	ok     bool // a solution exists from the current position
	push   solver.Push
}

func clearHint(h *hintState) { *h = hintState{} }

func dirWord(d rune) string {
	switch d {
	case 'l':
		return "left"
	case 'r':
		return "right"
	case 'u':
		return "up"
	case 'd':
		return "down"
	}
	return string(d)
}

func markHint(rows []string, p solver.Push) []string {
	y, x := p.Row-1, p.Col-1
	if y < 0 || y >= len(rows) {
		return rows
	}
	r := []rune(rows[y])
	if x < 0 || x >= len(r) {
		return rows
	}
	out := make([]string, len(rows))
	copy(out, rows)
	r[x] = 'H'
	out[y] = string(r)
	return out
}

func run(cfg Config, start int) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("interactive mode needs a terminal")
	}
	var cur *game.Game
	curLevel := start
	if start != 0 {
		g, err := cfg.Load(start)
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
	hint := &hintState{}
	draw := func() error {
		w, h, err := term.GetSize(int(os.Stdout.Fd()))
		if err != nil {
			w, h = 80, 24
		}
		var lines []string
		if inPlay {
			rows := cur.Rows()
			moves, pushes := cur.Counts()
			if hint.active && hint.ok {
				rows = markHint(rows, hint.push)
				lines = append(lines, rows...)
				lines = append(lines, fmt.Sprintf("hint: push the box at row %d, column %d %s", hint.push.Row, hint.push.Col, dirWord(hint.push.Dir)))
			} else if hint.active {
				lines = append(lines, rows...)
				lines = append(lines, "no solution from here: u undo, r restart")
			} else if cur.Solved() {
				lines = append(lines, rows...)
				lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", moves, pushes))
			} else {
				lines = append(lines, rows...)
				lines = append(lines, fmt.Sprintf("Level %d/%d  moves %d  pushes %d", curLevel, cfg.Total, moves, pushes))
			}
			if cur.Solved() && cfg.Progress != nil {
				cfg.Progress.Record(curLevel, moves)
			}
			lines = append(lines, "arrows/WASD move  u undo  r restart  Esc list  q quit  h hint")
		} else {
			visible := h - 3
			if visible < 1 {
				visible = 1
			}
			if visible > cfg.Total {
				visible = cfg.Total
			}
			startIdx := selection - 1
			if startIdx > cfg.Total-visible {
				startIdx = cfg.Total - visible
			}
			if startIdx < 0 {
				startIdx = 0
			}
			if selection-1 < startIdx {
				startIdx = selection - 1
			}
			if selection-1 >= startIdx+visible {
				startIdx = selection - visible
			}
			if startIdx < 0 {
				startIdx = 0
			}
			lines = append(lines, cfg.Title, fmt.Sprintf("Select a level (1-%d)", cfg.Total))
			for n := startIdx + 1; n <= startIdx+visible && n <= cfg.Total; n++ {
				mark := "  "
				if n == selection {
					mark = "> "
				}
				suffix := ""
				if cfg.Progress != nil {
					if best, ok := cfg.Progress.Best(n); ok {
						suffix = fmt.Sprintf(" \u2713 best %d moves", best)
					}
				}
				lines = append(lines, fmt.Sprintf("%sLevel %d%s", mark, n, suffix))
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
				quit, err := handlePlay(k, &cur, &curLevel, &selection, &inPlay, cfg, hint, draw)
				if err != nil {
					return err
				}
				if quit {
					return nil
				}
			} else {
				quit, err := handleList(k, &cur, &curLevel, &selection, &inPlay, cfg, draw)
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
func handlePlay(k key, cur **game.Game, curLevel *int, selection *int, inPlay *bool, cfg Config, hint *hintState, draw func() error) (bool, error) {
	g := *cur
	switch k.kind {
	case keyEsc:
		clearHint(hint)
		*inPlay = false
		*selection = *curLevel
		return false, draw()
	case keyEnter:
		if !g.Solved() {
			return false, nil
		}
		clearHint(hint)
		if *curLevel >= cfg.Total {
			*inPlay = false
			*selection = 1
			return false, draw()
		}
		next, err := cfg.Load(*curLevel + 1)
		if err != nil {
			return false, err
		}
		*curLevel++
		*cur = next
		return false, draw()
	case keyUp:
		g.Move(game.Up)
		clearHint(hint)
		return false, draw()
	case keyDown:
		g.Move(game.Down)
		clearHint(hint)
		return false, draw()
	case keyLeft:
		g.Move(game.Left)
		clearHint(hint)
		return false, draw()
	case keyRight:
		g.Move(game.Right)
		clearHint(hint)
		return false, draw()
	case keyRune:
		switch k.r {
		case 'q', 'Q':
			return true, nil
		case 'w', 'W':
			g.Move(game.Up)
			clearHint(hint)
			return false, draw()
		case 's', 'S':
			g.Move(game.Down)
			clearHint(hint)
			return false, draw()
		case 'a', 'A':
			g.Move(game.Left)
			clearHint(hint)
			return false, draw()
		case 'd', 'D':
			g.Move(game.Right)
			clearHint(hint)
			return false, draw()
		case 'u', 'U':
			g.Undo()
			clearHint(hint)
			return false, draw()
		case 'r', 'R':
			g.Restart()
			clearHint(hint)
			return false, draw()
		case 'h', 'H':
			if !g.Solved() {
				if res, ok, err := solver.SolveRows(g.Rows()); err == nil {
					if ok && res.Solution != "" {
						*hint = hintState{active: true, ok: true, push: res.First}
					} else if !ok {
						*hint = hintState{active: true, ok: false}
					}
				}
			}
			return false, draw()
		}
		return false, nil
	}
	return false, nil
}

// handleList returns (quit, error).
func handleList(k key, cur **game.Game, curLevel *int, selection *int, inPlay *bool, cfg Config, draw func() error) (bool, error) {
	switch k.kind {
	case keyEsc:
		return true, nil
	case keyUp:
		if *selection > 1 {
			*selection--
		}
		return false, draw()
	case keyDown:
		if *selection < cfg.Total {
			*selection++
		}
		return false, draw()
	case keyEnter:
		g, err := cfg.Load(*selection)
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
			if *selection < cfg.Total {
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
