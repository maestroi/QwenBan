package main

import (
	"fmt"
	"strings"
)

// Direction is one of the four moves a player can make.
type Direction int

const (
	DirLeft Direction = iota
	DirUp
	DirRight
	DirDown
)

func (d Direction) delta() (dx, dy int) {
	switch d {
	case DirLeft:
		return -1, 0
	case DirUp:
		return 0, -1
	case DirRight:
		return 1, 0
	case DirDown:
		return 0, 1
	}
	return 0, 0
}

// String names the direction the way status lines and hints print it.
func (d Direction) String() string {
	switch d {
	case DirLeft:
		return "left"
	case DirUp:
		return "up"
	case DirRight:
		return "right"
	case DirDown:
		return "down"
	}
	return "?"
}

// Game holds the Sokoban rules for one level: the board, the player, the
// moves/pushes counters and the undo stack. It knows nothing of screens.
type Game struct {
	Level, Moves, Pushes int
	board                [][]rune // current: # space . $ * @ +
	initial              [][]rune // pristine copy for Restart
	goals                [][]bool
	px, py               int // player position (col, row)
	undoStack            []undoStep
}

type undoStep struct {
	px, py int // player position before the move
	bx, by int // box position before the move (pushed only)
	d      Direction
	pushed bool
}

// NewGame builds a game from level text: rows of "# .$*@+ " (rectangular,
// exactly one player). xsb.go owns file-level validation (box=goal counts);
// this constructor owns the rules-relevant basics. Level numbering (built-ins)
// is the caller's: set Game.Level after building.
func NewGame(text string) (*Game, error) {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil, fmt.Errorf("empty level")
	}
	g := &Game{}
	width := -1
	for _, line := range strings.Split(text, "\n") {
		row := []rune(line)
		if width < 0 {
			width = len(row)
		} else if len(row) != width {
			return nil, fmt.Errorf("row %q is %d cells, want %d", line, len(row), width)
		}
		for _, c := range row {
			if strings.ContainsRune("# .$*@+", c) {
				continue
			}
			return nil, fmt.Errorf("bad cell %q", c)
		}
		g.board = append(g.board, row)
	}
	g.goals = make([][]bool, len(g.board))
	players := 0
	for y := range g.board {
		g.goals[y] = make([]bool, width)
		for x, c := range g.board[y] {
			if c == '.' || c == '*' || c == '+' {
				g.goals[y][x] = true
			}
			if c == '@' || c == '+' {
				players++
				g.px, g.py = x, y
			}
		}
	}
	if players != 1 {
		return nil, fmt.Errorf("%d players, want 1", players)
	}
	g.initial = copyBoard(g.board)
	return g, nil
}

func copyBoard(b [][]rune) [][]rune {
	c := make([][]rune, len(b))
	for i := range b {
		c[i] = append([]rune(nil), b[i]...)
	}
	return c
}

func (g *Game) cell(x, y int) rune { return g.board[y][x] }

func (g *Game) inBounds(x, y int) bool {
	return x >= 0 && x < len(g.board[0]) && y >= 0 && y < len(g.board)
}

// floorOrGoal is what an empty cell shows: '.' on a goal, space otherwise.
func (g *Game) floorOrGoal(x, y int) rune {
	if g.goals[y][x] {
		return '.'
	}
	return ' '
}

// playerRune is what the player shows on its cell: '+' on a goal, '@' on floor.
func (g *Game) playerRune(x, y int) rune {
	if g.goals[y][x] {
		return '+'
	}
	return '@'
}

// Move moves the player one cell in direction d, pushing a box when the
// target cell holds one and the cell beyond is free. It returns false for a
// blocked move (wall, or box against wall/box) and leaves board and counters
// untouched.
func (g *Game) Move(d Direction) bool {
	dx, dy := d.delta()
	nx, ny := g.px+dx, g.py+dy
	if !g.inBounds(nx, ny) || g.cell(nx, ny) == '#' {
		return false
	}
	pushed := false
	if c := g.cell(nx, ny); c == '$' || c == '*' {
		bx, by := g.px+2*dx, g.py+2*dy
		if !g.inBounds(bx, by) {
			return false
		}
		if c := g.cell(bx, by); c == '#' || c == '$' || c == '*' {
			return false
		}
		if g.goals[by][bx] {
			g.board[by][bx] = '*'
		} else {
			g.board[by][bx] = '$'
		}
		pushed = true
		g.undoStack = append(g.undoStack, undoStep{px: g.px, py: g.py, bx: nx, by: ny, d: d, pushed: true})
	} else {
		g.undoStack = append(g.undoStack, undoStep{px: g.px, py: g.py})
	}
	g.board[g.py][g.px] = g.floorOrGoal(g.px, g.py)
	g.board[ny][nx] = g.playerRune(nx, ny)
	g.px, g.py = nx, ny
	g.Moves++
	if pushed {
		g.Pushes++
	}
	return true
}

// Undo reverses the last move (and its push, if any), restoring the counters.
// An empty undo stack is a no-op.
func (g *Game) Undo() {
	if len(g.undoStack) == 0 {
		return
	}
	s := g.undoStack[len(g.undoStack)-1]
	g.undoStack = g.undoStack[:len(g.undoStack)-1]
	// Clear touched cells first: after a push the player stands on the box's
	// old cell, so the player cell must be cleared before the box goes back.
	if s.pushed {
		dx, dy := s.d.delta()
		bx2, by2 := s.bx+dx, s.by+dy
		g.board[by2][bx2] = g.floorOrGoal(bx2, by2)
	}
	g.board[g.py][g.px] = g.floorOrGoal(g.py, g.px)
	if s.pushed {
		if g.goals[s.by][s.bx] {
			g.board[s.by][s.bx] = '*'
		} else {
			g.board[s.by][s.bx] = '$'
		}
		g.Pushes--
	}
	g.board[s.py][s.px] = g.playerRune(s.px, s.py)
	g.px, g.py = s.px, s.py
	g.Moves--
}

// Restart resets the level to its initial state, counters and undo stack
// included.
func (g *Game) Restart() {
	g.board = copyBoard(g.initial)
	g.undoStack = nil
	g.Moves, g.Pushes = 0, 0
	for y := range g.initial {
		for x, c := range g.initial[y] {
			if c == '@' || c == '+' {
				g.px, g.py = x, y
			}
		}
	}
}

// Solved reports whether every goal cell holds a box.
func (g *Game) Solved() bool {
	for y := range g.board {
		for x := range g.board[y] {
			if g.goals[y][x] && g.cell(x, y) != '*' {
				return false
			}
		}
	}
	return true
}

// Rows renders the current board: # @ + $ * . space, one string per row.
func (g *Game) Rows() []string {
	rows := make([]string, len(g.board))
	for y := range g.board {
		rows[y] = string(g.board[y])
	}
	return rows
}
