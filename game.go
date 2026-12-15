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

// NewGame loads level n (1-100) and validates it: 10 rows of 10 cells from
// "# .$*@+", exactly one player ('@' or '+').
func NewGame(level int) (*Game, error) {
	text, err := Level(level)
	if err != nil {
		return nil, err
	}
	g := &Game{Level: level}
	for _, line := range strings.Split(text, "\n") {
		if len(line) != 10 {
			return nil, fmt.Errorf("level %d: row %q is %d cells, want 10", level, line, len(line))
		}
		row := []rune(line)
		for _, c := range row {
			if strings.ContainsRune("# .$*@+", c) {
				continue
			}
			return nil, fmt.Errorf("level %d: bad cell %q", level, c)
		}
		g.board = append(g.board, row)
	}
	if len(g.board) != 10 {
		return nil, fmt.Errorf("level %d: %d rows, want 10", level, len(g.board))
	}
	g.goals = make([][]bool, 10)
	players := 0
	for y := range g.board {
		g.goals[y] = make([]bool, 10)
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
		return nil, fmt.Errorf("level %d: %d players, want 1", level, players)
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
	return x >= 0 && x < 10 && y >= 0 && y < 10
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
