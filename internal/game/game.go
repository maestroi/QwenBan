// Package game is the pure Sokoban core: parse, move/push, undo,
// restart, solved, counters and row rendering. No I/O or terminal.
package game

import (
	"fmt"
	"strings"
)

// Dir is a movement direction, one of 'u', 'd', 'l', 'r'.
type Dir rune

const (
	Up    Dir = 'u'
	Down  Dir = 'd'
	Left  Dir = 'l'
	Right Dir = 'r'
)

// delta returns the (dx, dy) step for a direction.
func delta(d Dir) (int, int, bool) {
	switch d {
	case Up:
		return 0, -1, true
	case Down:
		return 0, 1, true
	case Left:
		return -1, 0, true
	case Right:
		return 1, 0, true
	}
	return 0, 0, false
}

type pos struct{ x, y int }

type snapshot struct {
	player pos
	boxes  map[pos]bool
	moves  int
	pushes int
}

func cloneBoxes(b map[pos]bool) map[pos]bool {
	out := make(map[pos]bool, len(b))
	for p := range b {
		out[p] = true
	}
	return out
}

// Game is a single Sokoban level in progress.
type Game struct {
	width   int
	height  int
	walls   map[pos]bool
	goals   map[pos]bool
	player  pos
	boxes   map[pos]bool
	moves   int
	pushes  int
	hist    []snapshot
	initial snapshot
}

// Parse builds a Game from rows using the standard Sokoban characters:
// '#' wall, '@' player, '+' player on a goal, '$' box, '*' box on a goal,
// '.' goal, ' ' floor.
func Parse(rows []string) (*Game, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("game: empty level")
	}
	g := &Game{
		height: len(rows),
		walls:  make(map[pos]bool),
		goals:  make(map[pos]bool),
		boxes:  make(map[pos]bool),
	}
	players := 0
	for y, row := range rows {
		if len(row) > g.width {
			g.width = len(row)
		}
		for x := 0; x < len(row); x++ {
			p := pos{x, y}
			switch row[x] {
			case '#':
				g.walls[p] = true
			case ' ':
			case '.':
				g.goals[p] = true
			case '$':
				g.boxes[p] = true
			case '*':
				g.boxes[p] = true
				g.goals[p] = true
			case '@':
				g.player = p
				players++
			case '+':
				g.player = p
				g.goals[p] = true
				players++
			default:
				return nil, fmt.Errorf("game: invalid character %q at (%d,%d)", row[x], x, y)
			}
		}
	}
	if players != 1 {
		return nil, fmt.Errorf("game: expected exactly one player, found %d", players)
	}
	if len(g.boxes) == 0 {
		return nil, fmt.Errorf("game: no boxes")
	}
	g.initial = g.snapshot()
	return g, nil
}

func (g *Game) snapshot() snapshot {
	return snapshot{player: g.player, boxes: cloneBoxes(g.boxes), moves: g.moves, pushes: g.pushes}
}

func (g *Game) restore(s snapshot) {
	g.player = s.player
	g.boxes = cloneBoxes(s.boxes)
	g.moves = s.moves
	g.pushes = s.pushes
}

// Move attempts to move the player one square in direction d.
// It returns false (and changes nothing, counts no move) when the move
// is into a wall, or a push into a wall or another box.
func (g *Game) Move(d Dir) bool {
	dx, dy, ok := delta(d)
	if !ok {
		return false
	}
	next := pos{g.player.x + dx, g.player.y + dy}
	if next.x < 0 || next.y < 0 || next.x >= g.width || next.y >= g.height || g.walls[next] {
		return false
	}
	if g.boxes[next] {
		beyond := pos{next.x + dx, next.y + dy}
		if beyond.x < 0 || beyond.y < 0 || beyond.x >= g.width || beyond.y >= g.height ||
			g.walls[beyond] || g.boxes[beyond] {
			return false
		}
		g.hist = append(g.hist, g.snapshot())
		delete(g.boxes, next)
		g.boxes[beyond] = true
		g.player = next
		g.moves++
		g.pushes++
		return true
	}
	g.hist = append(g.hist, g.snapshot())
	g.player = next
	g.moves++
	return true
}

// Undo undoes the last move, restoring a pushed box. It returns false
// when there is nothing to undo.
func (g *Game) Undo() bool {
	if len(g.hist) == 0 {
		return false
	}
	last := g.hist[len(g.hist)-1]
	g.hist = g.hist[:len(g.hist)-1]
	g.restore(last)
	return true
}

// Restart resets the level to its initial board with counters at 0.
func (g *Game) Restart() {
	g.restore(g.initial)
	g.hist = nil
}

// Solved reports whether every box is on a goal.
func (g *Game) Solved() bool {
	if len(g.boxes) == 0 {
		return false
	}
	for p := range g.boxes {
		if !g.goals[p] {
			return false
		}
	}
	return true
}

// Counts returns the number of moves and pushes made.
func (g *Game) Counts() (moves, pushes int) {
	return g.moves, g.pushes
}

// Rows renders the board as rows of standard Sokoban characters,
// padded to the level width with spaces.
func (g *Game) Rows() []string {
	out := make([]string, g.height)
	for y := 0; y < g.height; y++ {
		var b strings.Builder
		for x := 0; x < g.width; x++ {
			p := pos{x, y}
			switch {
			case g.walls[p]:
				b.WriteByte('#')
			case g.boxes[p] && g.goals[p]:
				b.WriteByte('*')
			case g.boxes[p]:
				b.WriteByte('$')
			case g.player == p && g.goals[p]:
				b.WriteByte('+')
			case g.player == p:
				b.WriteByte('@')
			case g.goals[p]:
				b.WriteByte('.')
			default:
				b.WriteByte(' ')
			}
		}
		out[y] = b.String()
	}
	return out
}
