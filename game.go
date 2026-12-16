package main

import "fmt"

// Game is one Sokoban level: the static map (walls, goals), the boxes, the
// player, the move/push counters and the undo history. No terminal code here.
type Game struct {
	w     int
	h     int
	walls []bool // w*h, true where the cell is a wall
	goals []bool // w*h, true where the cell is a goal
	boxes []bool // w*h, true where a box stands

	px, py int // player position

	initBoxes []bool // boxes as the level started, for Restart
	ipx, ipy  int    // player position as the level started

	moves   int
	pushes  int
	history []moveRecord
}

// moveRecord is what Undo needs to roll one move back: where the player was,
// which way it moved, and (for a push) which box moved.
type moveRecord struct {
	px, py int
	dx, dy int
	pushed bool
}

// NewGame parses board rows (standard Sokoban characters: # wall, @ player,
// + player on goal, $ box, * box on goal, . goal, space floor) into a Game.
func NewGame(rows []string) (*Game, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty level")
	}
	h := len(rows)
	w := len(rows[0])
	for _, r := range rows {
		if len(r) != w {
			return nil, fmt.Errorf("level rows differ in length")
		}
	}
	g := &Game{
		w:     w,
		h:     h,
		walls: make([]bool, w*h),
		goals: make([]bool, w*h),
		boxes: make([]bool, w*h),
	}
	playerFound := false
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			switch rows[y][x] {
			case '#':
				g.walls[i] = true
			case '@':
				g.px, g.py = x, y
				playerFound = true
			case '+':
				g.px, g.py = x, y
				g.goals[i] = true
				playerFound = true
			case '$':
				g.boxes[i] = true
			case '*':
				g.boxes[i] = true
				g.goals[i] = true
			case '.':
				g.goals[i] = true
			case ' ':
				// floor
			default:
				return nil, fmt.Errorf("unknown level character %q", rows[y][x])
			}
		}
	}
	if !playerFound {
		return nil, fmt.Errorf("level has no player")
	}
	g.initBoxes = append([]bool(nil), g.boxes...)
	g.ipx, g.ipy = g.px, g.py
	return g, nil
}

func (g *Game) at(x, y int) int { return y*g.w + x }

func (g *Game) inBounds(x, y int) bool { return x >= 0 && x < g.w && y >= 0 && y < g.h }

// Move moves the player one square in direction (dx,dy). Walking into a box
// pushes it one square when the square behind it is free (floor or goal).
// A move into a wall, or a push into a wall or another box, does nothing.
// It reports whether the player moved and whether that move was a push.
func (g *Game) Move(dx, dy int) (moved, pushed bool) {
	nx, ny := g.px+dx, g.py+dy
	if !g.inBounds(nx, ny) || g.walls[g.at(nx, ny)] {
		return false, false
	}
	if g.boxes[g.at(nx, ny)] {
		bx, by := nx+dx, ny+dy
		if !g.inBounds(bx, by) || g.walls[g.at(bx, by)] || g.boxes[g.at(bx, by)] {
			return false, false
		}
		g.history = append(g.history, moveRecord{px: g.px, py: g.py, dx: dx, dy: dy, pushed: true})
		g.boxes[g.at(nx, ny)] = false
		g.boxes[g.at(bx, by)] = true
		g.px, g.py = nx, ny
		g.moves++
		g.pushes++
		return true, true
	}
	g.history = append(g.history, moveRecord{px: g.px, py: g.py, dx: dx, dy: dy})
	g.px, g.py = nx, ny
	g.moves++
	return true, false
}

// Undo rolls back the last move (a push is undone together with its box),
// as many times as there are moves. It reports whether a move was undone.
func (g *Game) Undo() bool {
	if len(g.history) == 0 {
		return false
	}
	rec := g.history[len(g.history)-1]
	g.history = g.history[:len(g.history)-1]
	if rec.pushed {
		// The box sits one square further along the move direction.
		bx, by := rec.px+2*rec.dx, rec.py+2*rec.dy
		g.boxes[g.at(bx, by)] = false
		g.boxes[g.at(rec.px+rec.dx, rec.py+rec.dy)] = true
		g.pushes--
	}
	g.px, g.py = rec.px, rec.py
	g.moves--
	return true
}

// Restart resets the level to how it started: boxes and player back to their
// first squares, counters and history cleared.
func (g *Game) Restart() {
	g.boxes = append([]bool(nil), g.initBoxes...)
	g.px, g.py = g.ipx, g.ipy
	g.moves, g.pushes = 0, 0
	g.history = nil
}

// Solved reports whether every box stands on a goal.
func (g *Game) Solved() bool {
	boxes := 0
	for i := range g.boxes {
		if g.boxes[i] {
			boxes++
			if !g.goals[i] {
				return false
			}
		}
	}
	return boxes > 0
}

// Moves and Pushes are the counters shown in the status line.
func (g *Game) Moves() int  { return g.moves }
func (g *Game) Pushes() int { return g.pushes }

// Render draws the board with the standard Sokoban characters, one cell per
// square: # wall, @ player, + player on goal, $ box, * box on goal, . goal,
// space floor.
func (g *Game) Render() []string {
	rows := make([]string, 0, g.h)
	for y := 0; y < g.h; y++ {
		row := make([]byte, 0, g.w)
		for x := 0; x < g.w; x++ {
			i := g.at(x, y)
			switch {
			case g.walls[i]:
				row = append(row, '#')
			case g.boxes[i]:
				if g.goals[i] {
					row = append(row, '*')
				} else {
					row = append(row, '$')
				}
			case x == g.px && y == g.py:
				if g.goals[i] {
					row = append(row, '+')
				} else {
					row = append(row, '@')
				}
			case g.goals[i]:
				row = append(row, '.')
			default:
				row = append(row, ' ')
			}
		}
		rows = append(rows, string(row))
	}
	return rows
}
