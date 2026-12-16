// Package sokoban is the pure game engine: level parsing, the move and push
// rules, undo, restart, solved detection and board rendering. No I/O, no
// terminal, no levels — the frontend feeds it rows and reads them back.
package sokoban

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Dir is a direction of movement.
type Dir int

// The four directions.
const (
	Up Dir = iota
	Down
	Left
	Right
)

var deltas = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

type pos struct{ r, c int }

type histEntry struct {
	player  pos // player square before the move
	pushed  bool
	boxFrom pos // box's square before a push
	boxTo   pos // box's square after a push
}

// Game is one played level.
type Game struct {
	cells   []string // level rows, kept for dimensions
	walls   map[pos]bool
	goals   map[pos]bool
	boxes   map[pos]bool
	player  pos
	startP  pos
	startB  []pos
	moves   int
	pushes  int
	history []histEntry
}

// NewLevel parses a level's rows in the standard Sokoban characters
// (`#` wall, `@` player, `+` player on goal, `$` box, `*` box on goal,
// `.` goal, space floor) and returns a fresh game.
func NewLevel(rows string) (*Game, error) {
	lines := strings.Split(rows, "\n")
	if len(lines) == 0 || lines[0] == "" {
		return nil, errors.New("empty level")
	}
	g := &Game{
		cells: append([]string(nil), lines...),
		walls: map[pos]bool{},
		goals: map[pos]bool{},
		boxes: map[pos]bool{},
	}
	players := 0
	for r, row := range lines {
		if r > 0 && len(row) != len(lines[0]) {
			return nil, fmt.Errorf("level: row %d is %d wide, want %d", r+1, len(row), len(lines[0]))
		}
		for c, ch := range row {
			p := pos{r, c}
			switch ch {
			case '#':
				g.walls[p] = true
			case '.':
				g.goals[p] = true
			case '$':
				g.boxes[p] = true
			case '*':
				g.boxes[p] = true
				g.goals[p] = true
			case '@':
				g.player, players = p, players+1
			case '+':
				g.player, players = p, players+1
				g.goals[p] = true
			case ' ':
			default:
				return nil, fmt.Errorf("level: unknown character %q at row %d col %d", ch, r+1, c+1)
			}
		}
	}
	if players != 1 {
		return nil, fmt.Errorf("level: %d players, want 1", players)
	}
	if len(g.boxes) == 0 {
		return nil, errors.New("level has no boxes")
	}
	g.startP = g.player
	for b := range g.boxes {
		g.startB = append(g.startB, b)
	}
	return g, nil
}

func (g *Game) inside(p pos) bool {
	return p.r >= 0 && p.r < len(g.cells) && p.c >= 0 && p.c < len(g.cells[p.r])
}

// Move moves the player one square in direction d. Walking into a box pushes
// it one square if the square behind it is floor or a goal; a move into a
// wall, or a push into a wall or another box, does nothing and returns false
// (it counts no move).
func (g *Game) Move(d Dir) bool {
	dr, dc := deltas[d][0], deltas[d][1]
	np := pos{g.player.r + dr, g.player.c + dc}
	if !g.inside(np) || g.walls[np] {
		return false
	}
	if g.boxes[np] {
		nb := pos{np.r + dr, np.c + dc}
		if !g.inside(nb) || g.walls[nb] || g.boxes[nb] {
			return false
		}
		g.history = append(g.history, histEntry{player: g.player, pushed: true, boxFrom: np, boxTo: nb})
		delete(g.boxes, np)
		g.boxes[nb] = true
		g.player = np
		g.pushes++
		g.moves++
		return true
	}
	g.history = append(g.history, histEntry{player: g.player})
	g.player = np
	g.moves++
	return true
}

// Undo undoes the last move — a push is undone with its box — and reports
// whether there was a move to undo.
func (g *Game) Undo() bool {
	if len(g.history) == 0 {
		return false
	}
	h := g.history[len(g.history)-1]
	g.history = g.history[:len(g.history)-1]
	if h.pushed {
		delete(g.boxes, h.boxTo)
		g.boxes[h.boxFrom] = true
		g.pushes--
	}
	g.player = h.player
	g.moves--
	return true
}

// Restart returns the game to the level's starting position.
func (g *Game) Restart() {
	g.player = g.startP
	g.boxes = make(map[pos]bool, len(g.startB))
	for _, b := range g.startB {
		g.boxes[b] = true
	}
	g.moves, g.pushes = 0, 0
	g.history = nil
}

// Solved reports whether every box is on a goal.
func (g *Game) Solved() bool {
	for b := range g.boxes {
		if !g.goals[b] {
			return false
		}
	}
	return true
}

// Moves is the number of moves made so far.
func (g *Game) Moves() int { return g.moves }

// Pushes is the number of pushes so far.
func (g *Game) Pushes() int { return g.pushes }

// Pos is a board square, counted from 0.
type Pos struct{ R, C int }

// Board is a plain snapshot of a game's position: the level's walls and goals,
// the boxes and the player. The solver works on snapshots so it never mutates
// the game.
type Board struct {
	W, H   int
	Wall   []bool // H*W, row-major: true = wall
	Goal   []bool // H*W, row-major: true = goal
	Boxes  []Pos  // the boxes' squares
	Player Pos
}

// Board snapshots the current position.
func (g *Game) Board() Board {
	b := Board{
		W:      len(g.cells[0]),
		H:      len(g.cells),
		Wall:   make([]bool, len(g.cells)*len(g.cells[0])),
		Goal:   make([]bool, len(g.cells)*len(g.cells[0])),
		Boxes:  make([]Pos, 0, len(g.boxes)),
		Player: Pos{g.player.r, g.player.c},
	}
	for r := 0; r < b.H; r++ {
		for c := 0; c < b.W; c++ {
			p := pos{r, c}
			i := r*b.W + c
			b.Wall[i] = g.walls[p]
			b.Goal[i] = g.goals[p]
		}
	}
	for p := range g.boxes {
		b.Boxes = append(b.Boxes, Pos{p.r, p.c})
	}
	sort.Slice(b.Boxes, func(i, j int) bool {
		a, c := b.Boxes[i], b.Boxes[j]
		return a.R < c.R || (a.R == c.R && a.C < c.C)
	})
	return b
}

// Rows renders the board in the standard Sokoban characters: `#` wall, `@`
// player, `+` player on goal, `$` box, `*` box on goal, `.` goal, space floor.
func (g *Game) Rows() []string {
	out := make([]string, len(g.cells))
	for r, row := range g.cells {
		var b strings.Builder
		b.Grow(len(row))
		for c := 0; c < len(row); c++ {
			p := pos{r, c}
			ch := ' '
			switch {
			case g.walls[p]:
				ch = '#'
			case g.boxes[p]:
				if g.goals[p] {
					ch = '*'
				} else {
					ch = '$'
				}
			case g.player == p:
				if g.goals[p] {
					ch = '+'
				} else {
					ch = '@'
				}
			case g.goals[p]:
				ch = '.'
			}
			b.WriteByte(byte(ch))
		}
		out[r] = b.String()
	}
	return out
}
