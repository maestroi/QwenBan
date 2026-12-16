package main

import "fmt"

// Board is one Sokoban puzzle: a static grid of walls, floors and goals,
// plus the dynamic state (player position, box positions).
// The grid holds only '#', ' ' and '.' (the standard Sokoban characters);
// boxes and the player are overlaid at render time.
type Board struct {
	w, h   int
	grid   []byte // w*h bytes: '#', ' ' or '.'
	goals  []bool // w*h, true where the grid byte is '.'
	boxes  [][2]int
	px, py int
}

// Parse builds a Board from 10 rows of the standard Sokoban characters.
// It returns an error if the rows are ragged, contain unknown characters,
// hold no player, or hold more than one player.
func Parse(rows []string) (Board, error) {
	b := Board{}
	if len(rows) == 0 {
		return b, fmt.Errorf("empty board")
	}
	b.h = len(rows)
	b.w = len(rows[0])
	for y, r := range rows {
		if len(r) != b.w {
			return b, fmt.Errorf("row %d is %d wide, want %d", y, len(r), b.w)
		}
	}
	b.grid = make([]byte, b.w*b.h)
	b.goals = make([]bool, b.w*b.h)
	players := 0
	for y, r := range rows {
		for x, c := range r {
			i := y*b.w + x
			switch c {
			case '#':
				b.grid[i] = '#'
			case ' ', '.':
				b.grid[i] = ' '
				b.goals[i] = c == '.'
			case '@', '+':
				b.grid[i] = ' '
				b.goals[i] = c == '+'
				b.px, b.py = x, y
				players++
			case '$', '*':
				b.grid[i] = ' '
				b.goals[i] = c == '*'
				b.boxes = append(b.boxes, [2]int{x, y})
			default:
				return b, fmt.Errorf("row %d: unknown character %q", y, string(c))
			}
		}
	}
	if players != 1 {
		return b, fmt.Errorf("board has %d players, want 1", players)
	}
	return b, nil
}

// isFree reports whether (x, y) is inside the board and not a wall.
func (b Board) isFree(x, y int) bool {
	if x < 0 || y < 0 || x >= b.w || y >= b.h {
		return false
	}
	return b.grid[y*b.w+x] != '#'
}

// boxAt reports the index of the box on (x, y), or -1.
func (b Board) boxAt(x, y int) int {
	for i, p := range b.boxes {
		if p[0] == x && p[1] == y {
			return i
		}
	}
	return -1
}

func (b Board) isGoal(x, y int) bool {
	return b.goals[y*b.w+x]
}

// Render returns the board as rows of the standard Sokoban characters:
// '#' wall, '@' player, '+' player on goal, '$' box, '*' box on goal,
// '.' goal, space floor.
func (b Board) Render() []string {
	out := make([]string, 0, b.h)
	for y := 0; y < b.h; y++ {
		row := make([]byte, 0, b.w)
		for x := 0; x < b.w; x++ {
			i := y*b.w + x
			c := b.grid[i]
			switch {
			case c == '#':
				row = append(row, '#')
			case x == b.px && y == b.py:
				if b.isGoal(x, y) {
					row = append(row, '+')
				} else {
					row = append(row, '@')
				}
			case b.boxAt(x, y) >= 0:
				if b.isGoal(x, y) {
					row = append(row, '*')
				} else {
					row = append(row, '$')
				}
			case b.isGoal(x, y):
				row = append(row, '.')
			default:
				row = append(row, ' ')
			}
		}
		out = append(out, string(row))
	}
	return out
}

// histEntry records one move so Undo can take it back exactly.
type histEntry struct {
	px, py         int // player position before the move
	boxFrom, boxTo [2]int
	hasBox         bool
}

// Game is a playable level: board state, counters and undo history.
type Game struct {
	b      Board
	start  Board
	moves  int
	pushes int
	hist   []histEntry
}

// NewGame starts a fresh game on b. The start snapshot owns its own box
// slice, so playing never corrupts it.
func NewGame(b Board) *Game {
	start := b
	start.boxes = append([][2]int(nil), b.boxes...)
	return &Game{b: b, start: start}
}

// Board returns the current board (for rendering).
func (g *Game) Board() Board { return g.b }

// Moves and Pushes are the counters shown on the status line.
func (g *Game) Moves() int    { return g.moves }
func (g *Game) Pushes() int   { return g.pushes }
func (g *Game) CanUndo() bool { return len(g.hist) > 0 }

// Move moves the player one square in (dx, dy). Walking into a box pushes
// it one square if the square beyond is free floor or goal. A move into a
// wall, or a push into a wall or another box, is blocked: nothing changes
// and no move is counted. It reports whether the move happened.
func (g *Game) Move(dx, dy int) bool {
	nx, ny := g.b.px+dx, g.b.py+dy
	if !g.b.isFree(nx, ny) {
		return false
	}
	e := histEntry{px: g.b.px, py: g.b.py}
	if bi := g.b.boxAt(nx, ny); bi >= 0 {
		bx, by := nx+dx, ny+dy
		if !g.b.isFree(bx, by) || g.b.boxAt(bx, by) >= 0 {
			return false
		}
		e.boxFrom, e.boxTo = [2]int{nx, ny}, [2]int{bx, by}
		e.hasBox = true
		g.b.boxes[bi] = [2]int{bx, by}
		g.pushes++
	}
	g.b.px, g.b.py = nx, ny
	g.moves++
	g.hist = append(g.hist, e)
	return true
}

// Undo takes back the last move (a push together with its box), as many
// times as there are moves.
func (g *Game) Undo() {
	if len(g.hist) == 0 {
		return
	}
	e := g.hist[len(g.hist)-1]
	g.hist = g.hist[:len(g.hist)-1]
	if e.hasBox {
		for i := range g.b.boxes {
			if g.b.boxes[i] == e.boxTo {
				g.b.boxes[i] = e.boxFrom
				break
			}
		}
		g.pushes--
	}
	g.b.px, g.b.py = e.px, e.py
	g.moves--
}

// Restart puts the level back to its start, counters and history included.
func (g *Game) Restart() {
	g.b = g.start
	g.b.boxes = append([][2]int(nil), g.start.boxes...)
	g.moves, g.pushes = 0, 0
	g.hist = nil
}

// Solved reports whether every box is on a goal.
func (g *Game) Solved() bool {
	for _, p := range g.b.boxes {
		if !g.b.isGoal(p[0], p[1]) {
			return false
		}
	}
	return true
}
