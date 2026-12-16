// Package game holds the Sokoban rules: moving, pushing, undo, restart and
// the solved check. It does no I/O.
package game

import "fmt"

// Dir is a movement direction.
type Dir int

// The four directions.
const (
	Up Dir = iota
	Down
	Left
	Right
)

// DirFromLetter maps a Sokoban solution letter to a direction. Both cases
// are accepted; upper case only marks that the move is usually a push, the
// game works out pushes itself.
func DirFromLetter(c byte) (Dir, bool) {
	switch c {
	case 'u', 'U':
		return Up, true
	case 'd', 'D':
		return Down, true
	case 'l', 'L':
		return Left, true
	case 'r', 'R':
		return Right, true
	}
	return 0, false
}

// Game is one Sokoban board.
type Game struct {
	w, h    int
	walls   []bool
	goals   []bool
	boxes   []bool
	initial []string
	px, py  int
	moves   int
	pushes  int
	hist    []undoStep
}

type undoStep struct {
	px, py  int
	moved   bool
	pushed  bool
	boxFrom int
	boxTo   int
}

// New parses rows (standard Sokoban characters: # wall, @ player, + player
// on goal, $ box, * box on goal, . goal, space floor) and returns a fresh
// game. It returns an error for malformed boards.
func New(rows []string) (*Game, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("game: empty board")
	}
	g := &Game{w: len(rows[0]), h: len(rows)}
	g.walls = make([]bool, g.w*g.h)
	g.goals = make([]bool, g.w*g.h)
	g.boxes = make([]bool, g.w*g.h)
	player := -1
	for y, row := range rows {
		if len(row) != g.w {
			return nil, fmt.Errorf("game: row %d has width %d, want %d", y, len(row), g.w)
		}
		for x := 0; x < g.w; x++ {
			i := y*g.w + x
			switch row[x] {
			case '#':
				g.walls[i] = true
			case '@':
				if player >= 0 {
					return nil, fmt.Errorf("game: more than one player")
				}
				player = i
			case '+':
				if player >= 0 {
					return nil, fmt.Errorf("game: more than one player")
				}
				player = i
				g.goals[i] = true
			case '$':
				g.boxes[i] = true
			case '*':
				g.boxes[i] = true
				g.goals[i] = true
			case '.':
				g.goals[i] = true
			case ' ':
			default:
				return nil, fmt.Errorf("game: bad character %q at %d,%d", row[x], x, y)
			}
		}
	}
	if player < 0 {
		return nil, fmt.Errorf("game: no player")
	}
	g.px, g.py = player%g.w, player/g.w
	g.initial = append([]string(nil), rows...)
	if !anyBox(g.boxes) {
		return nil, fmt.Errorf("game: no boxes")
	}
	return g, nil
}

func anyBox(b []bool) bool {
	for _, v := range b {
		if v {
			return true
		}
	}
	return false
}

func (g *Game) at(x, y int) int { return y*g.w + x }

func (g *Game) inBounds(x, y int) bool { return x >= 0 && x < g.w && y >= 0 && y < g.h }

// Move moves the player one square in direction d, pushing a box when the
// square behind it is free. It returns false (and changes nothing, counting
// no move) when the move is into a wall, or a push into a wall or another
// box.
func (g *Game) Move(d Dir) bool {
	var dx, dy int
	switch d {
	case Up:
		dy = -1
	case Down:
		dy = 1
	case Left:
		dx = -1
	case Right:
		dx = 1
	default:
		return false
	}
	nx, ny := g.px+dx, g.py+dy
	if !g.inBounds(nx, ny) || g.walls[g.at(nx, ny)] {
		return false
	}
	step := undoStep{px: g.px, py: g.py}
	if g.boxes[g.at(nx, ny)] {
		bx, by := nx+dx, ny+dy
		if !g.inBounds(bx, by) || g.walls[g.at(bx, by)] || g.boxes[g.at(bx, by)] {
			return false
		}
		from, to := g.at(nx, ny), g.at(bx, by)
		g.boxes[from] = false
		g.boxes[to] = true
		step.moved, step.pushed = true, true
		step.boxFrom, step.boxTo = from, to
		g.pushes++
	} else {
		step.moved = true
	}
	g.px, g.py = nx, ny
	g.moves++
	g.hist = append(g.hist, step)
	return true
}

// Undo reverses the last move; a push is undone with its box. It does
// nothing when there is nothing to undo.
func (g *Game) Undo() {
	if len(g.hist) == 0 {
		return
	}
	step := g.hist[len(g.hist)-1]
	g.hist = g.hist[:len(g.hist)-1]
	if step.pushed {
		g.boxes[step.boxTo] = false
		g.boxes[step.boxFrom] = true
		g.pushes--
	}
	g.px, g.py = step.px, step.py
	g.moves--
}

// Restart resets the board to its initial state, clearing counters and the
// undo stack.
func (g *Game) Restart() {
	fresh, err := New(g.initial)
	if err != nil {
		panic("game: Restart on an invalid board: " + err.Error())
	}
	*g = *fresh
}

// Solved reports whether every box is on a goal.
func (g *Game) Solved() bool {
	for i, b := range g.boxes {
		if b && !g.goals[i] {
			return false
		}
	}
	return true
}

// Moves returns the number of counted moves.
func (g *Game) Moves() int { return g.moves }

// Pushes returns the number of counted pushes.
func (g *Game) Pushes() int { return g.pushes }

// Rows returns the board in standard Sokoban characters.
func (g *Game) Rows() []string {
	out := make([]string, g.h)
	for y := 0; y < g.h; y++ {
		row := make([]byte, g.w)
		for x := 0; x < g.w; x++ {
			i := g.at(x, y)
			switch {
			case g.walls[i]:
				row[x] = '#'
			case i == g.at(g.px, g.py):
				if g.goals[i] {
					row[x] = '+'
				} else {
					row[x] = '@'
				}
			case g.boxes[i]:
				if g.goals[i] {
					row[x] = '*'
				} else {
					row[x] = '$'
				}
			case g.goals[i]:
				row[x] = '.'
			default:
				row[x] = ' '
			}
		}
		out[y] = string(row)
	}
	return out
}
