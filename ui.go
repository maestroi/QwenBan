package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"qwenban/internal/game"
	"qwenban/internal/levels"
	"qwenban/internal/progress"
	"qwenban/internal/solver"
)

// The two screens: the level list and a level being played.
const (
	modeList = iota
	modeLevel
)

type ui struct {
	mode     int
	selected int // list selection, 1-based over the set's levels
	level    int // level being played, 1-based
	g        *game.State
	file     [][]string      // a played file's levels; nil = the built-ins
	title    string          // the file's base name, for file lists
	store    *progress.Store // nil in tests; progress for file sets
	set      string          // progress set label ("builtin" or the file name)
	best     map[int]int     // best moves per solved level of the set
	hintBox  int             // square of the hinted box; -1 = no hint
	hintDir  game.Dir        // direction the hinted box is pushed
	hintDead bool            // the position cannot be solved any more
}

const keyHint = "arrows/WASD move  u undo  r restart  Esc list  q quit"
const listHint = "arrows/W-S select  Enter play  q/Esc quit"

// runTUI plays the game on the terminal: the built-in level list, or
// the list of a level file when fileLevels is given (titled by the
// file's name), or straight into startLevel (0 = start at the list).
// The terminal is put in raw mode on an alternate screen and restored
// exactly on the way out.
func runTUI(startLevel int, fileLevels [][]string, fileTitle string) error {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return errors.New("not a terminal (use --headless to play without one)")
	}
	defer term.Restore(fd, old)

	out := os.Stdout
	fmt.Fprint(out, "\x1b[?1049h\x1b[2J\x1b[?25l")
	defer fmt.Fprint(out, "\x1b[?25h\x1b[?1049l")

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)

	keys := make(chan byte, 256)
	go func() {
		b := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(b)
			if n > 0 {
				keys <- b[0]
			}
			if err != nil {
				close(keys)
				return
			}
		}
	}()

	u := &ui{mode: modeList, selected: 1, file: fileLevels, title: filepath.Base(fileTitle), hintBox: -1}
	if fileLevels != nil {
		// Progress is kept per level file; the built-in set has none.
		u.store = progress.Load(progress.Dir())
		u.set = filepath.Base(fileTitle)
		u.best = u.store.Best(u.set)
		defer u.store.Save()
	}
	if startLevel > 0 {
		if err := u.startLevel(startLevel); err != nil {
			return err
		}
	}
	for {
		draw(out, u)
		select {
		case <-winch:
			// Redraw the board in place at the new size.
		case b, ok := <-keys:
			if !ok {
				return nil
			}
			if quit := u.key(b, keys); quit {
				return nil
			}
		}
	}
}

// startLevel begins level n (1-based) of the built-ins or of the file.
func (u *ui) startLevel(n int) error {
	var rows []string
	var err error
	if u.file != nil {
		if n < 1 || n > len(u.file) {
			return fmt.Errorf("level %d out of range (1-%d) in %s", n, len(u.file), u.title)
		}
		rows = u.file[n-1]
	} else {
		rows, err = levels.Level(n)
		if err != nil {
			return err
		}
	}
	u.mode, u.level, u.g, u.selected = modeLevel, n, game.New(rows), n
	u.hintBox, u.hintDead = -1, false
	return nil
}

// count is the number of levels of the set being played.
func (u *ui) count() int {
	if u.file != nil {
		return len(u.file)
	}
	return levels.Count()
}

// key handles one input byte; escape sequences are collected from keys.
// It reports whether the game should quit.
func (u *ui) key(b byte, keys <-chan byte) bool {
	switch b {
	case 'q':
		return true
	case '\r', '\n':
		u.enter()
	case 'u':
		if u.mode == modeLevel {
			u.g.Undo()
			u.clearHint()
		}
	case 'r':
		if u.mode == modeLevel {
			u.g.Restart()
			u.clearHint()
		}
	case 'h':
		if u.mode == modeLevel {
			u.hint()
		}
	case 0x03: // Ctrl-C, in case raw mode got in the way
		return true
	case 'w', 'W':
		u.move(game.Up)
	case 's', 'S':
		u.move(game.Down)
	case 'a', 'A':
		u.move(game.Left)
	case 'd', 'D':
		u.move(game.Right)
	case 0x1b:
		return u.escape(keys)
	}
	return false
}

// escape reads what follows a lone Escape: an arrow key (ESC [ A-D or
// ESC O A-D) or nothing at all. It reports whether the game should quit:
// a lone Escape leaves a level for the list, and quits from the list.
func (u *ui) escape(keys <-chan byte) bool {
	timeout := time.After(100 * time.Millisecond)
	for {
		select {
		case b, ok := <-keys:
			if !ok {
				return true
			}
			switch b {
			case '[', 'O':
				// start of an arrow sequence, read the final letter
			case 'A':
				u.move(game.Up)
				return false
			case 'B':
				u.move(game.Down)
				return false
			case 'C':
				u.move(game.Right)
				return false
			case 'D':
				u.move(game.Left)
				return false
			default:
				return false // unknown sequence, drop it
			}
			timeout = time.After(100 * time.Millisecond)
		case <-timeout:
			if u.mode == modeLevel {
				u.mode, u.level, u.g = modeList, 0, nil
				return false
			}
			return true // lone Escape on the list quits
		}
	}
}

// move moves the player, or the list selection, in dir.
func (u *ui) move(dir game.Dir) {
	if u.mode == modeLevel {
		u.g.Move(dir)
		u.clearHint()
		if u.g.Solved() && u.store != nil {
			u.store.Record(u.set, u.level, u.g.Moves())
		}
		return
	}
	dr, dc := dir.Delta()
	sel := u.selected + dr*10 + dc
	if sel < 1 {
		sel = 1
	}
	if sel > u.count() {
		sel = u.count()
	}
	u.selected = sel
}

// enter plays the selected level, or the next level when solved.
func (u *ui) enter() {
	if u.mode == modeList {
		u.startLevel(u.selected)
		return
	}
	if u.g.Solved() {
		if u.level >= u.count() {
			u.mode, u.level, u.g = modeList, 0, nil
			return
		}
		u.startLevel(u.level + 1)
	}
}

// hint marks the box to push next, from the current position: the
// solver's first push, or the dead-end message when the position
// cannot be solved any more.
func (u *ui) hint() {
	u.clearHint()
	if u.g.Solved() {
		return
	}
	b := u.g.Board()
	pushes, _, err := solver.Solve(b)
	if errors.Is(err, solver.ErrNoSolution) {
		u.hintDead = true
		return
	}
	if err != nil || len(pushes) == 0 {
		return
	}
	u.hintBox = pushes[0].Box
	u.hintDir = pushes[0].Dir
}

// clearHint drops the hint mark; a move, undo or restart invalidates it.
func (u *ui) clearHint() {
	u.hintBox, u.hintDead = -1, false
}

// dirWord names a direction the way the hint line does.
func dirWord(d game.Dir) string {
	switch d {
	case game.Up:
		return "up"
	case game.Down:
		return "down"
	case game.Left:
		return "left"
	case game.Right:
		return "right"
	}
	return "?"
}

// draw paints the whole screen in place from the top-left corner: every
// row is positioned and erased to end-of-line, blank rows included, so
// nothing of the other screen is left behind and nothing clears the
// screen (only the entry clear in runTUI does that).
func draw(out io.Writer, u *ui) {
	var b strings.Builder
	b.WriteString("\x1b[H")
	lines := make([]string, 0, 16)
	if u.mode == modeList {
		lines = u.listLines()
	} else {
		lines = u.levelLines()
	}
	for i, text := range lines {
		fmt.Fprintf(&b, "\x1b[%d;1H%s\x1b[K", i+1, text)
	}
	b.WriteString("\x1b[0m")
	io.WriteString(out, b.String())
}

// listLines draws the level list: the built-in grid when there is no
// file, otherwise the file's levels titled by its name, solved ones
// marked with a check and the selection's best result below.
func (u *ui) listLines() []string {
	if u.file == nil {
		lines := []string{"qwenban - levels 1-100", ""}
		for row := 0; row < 10; row++ {
			parts := make([]string, 0, 10)
			for col := 0; col < 10; col++ {
				n := row*10 + col + 1
				if n > levels.Count() {
					break
				}
				if n == u.selected {
					parts = append(parts, fmt.Sprintf("[%3d]", n))
				} else {
					parts = append(parts, fmt.Sprintf(" %3d ", n))
				}
			}
			lines = append(lines, strings.Join(parts, "  "))
		}
		return append(lines, "", listHint)
	}
	count := len(u.file)
	pages := (count + 99) / 100
	page := (u.selected - 1) / 100
	title := fmt.Sprintf("qwenban - %s - levels 1-%d", u.title, count)
	if pages > 1 {
		title += fmt.Sprintf("  page %d/%d", page+1, pages)
	}
	lines := []string{title, ""}
	for row := 0; row < 10; row++ {
		parts := make([]string, 0, 10)
		for col := 0; col < 10; col++ {
			n := page*100 + row*10 + col + 1
			if n > count {
				break
			}
			parts = append(parts, listCell(u, n))
		}
		lines = append(lines, strings.Join(parts, " "))
	}
	lines = append(lines, "")
	if best := u.best[u.selected]; best > 0 {
		lines = append(lines, fmt.Sprintf("best %d moves", best))
	} else {
		lines = append(lines, "")
	}
	return append(lines, listHint)
}

// listCell draws one entry of a file's level list, 7 columns wide:
// the selection in brackets, solved levels with a check.
func listCell(u *ui, n int) string {
	solved := u.best[n] > 0
	switch {
	case n == u.selected && solved:
		return fmt.Sprintf("[✓%4d]", n)
	case n == u.selected:
		return fmt.Sprintf("[ %4d]", n)
	case solved:
		return fmt.Sprintf(" %4d ✓", n)
	default:
		return fmt.Sprintf(" %4d ", n)
	}
}

// levelLines draws the level being played: the board (the hinted box
// marked with &), the counters, and the solved line, the hint, the
// dead-end message or the key hint.
func (u *ui) levelLines() []string {
	board := u.g.Render()
	if u.hintBox >= 0 && len(board) > 0 {
		w := len(board[0])
		r, c := u.hintBox/w, u.hintBox%w
		if r < len(board) && c < len(board[r]) {
			row := []byte(board[r])
			if row[c] == '$' || row[c] == '*' {
				row[c] = '&'
				board[r] = string(row)
			}
		}
	}
	lines := append([]string(nil), board...)
	for len(lines) < 11 {
		lines = append(lines, "")
	}
	total := 100
	if u.file != nil {
		total = len(u.file)
	}
	lines = append(lines, fmt.Sprintf("Level %d/%d  moves %d  pushes %d", u.level, total, u.g.Moves(), u.g.Pushes()))
	switch {
	case u.g.Solved():
		lines = append(lines, fmt.Sprintf("Solved in %d moves, %d pushes. Enter: next level", u.g.Moves(), u.g.Pushes()))
	case u.hintDead:
		lines = append(lines, "no solution from here: u undo, r restart")
	case u.hintBox >= 0:
		w := 0
		if len(board) > 0 {
			w = len(board[0])
		}
		lines = append(lines, fmt.Sprintf("hint: push the box at row %d, column %d %s", u.hintBox/w+1, u.hintBox%w+1, dirWord(u.hintDir)))
	default:
		lines = append(lines, keyHint)
	}
	return append(lines, "")
}
