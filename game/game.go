// Package game holds the pure Sokoban rules: level parsing, moves and
// pushes, undo, counters and the solved test. No terminal I/O lives here.
package game

import (
	"fmt"
	"strings"
)

// Dir is one of the four movement directions.
type Dir int

// The four directions.
const (
	Up Dir = iota
	Down
	Left
	Right
)

// dx/dy for each direction, row/column offsets.
var deltas = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// Level is a parsed Sokoban level: walls, goals, boxes and the player start.
type Level struct {
	W, H   int
	walls  []bool
	goals  []bool
	boxes  []bool
	player int
}

// ParseLevel parses one level given as rows of Sokoban characters:
// '#' wall, '@' player, '+' player on goal, '$' box, '*' box on goal,
// '.' goal, space floor. Any other character is an error.
func ParseLevel(text string) (Level, error) {
	rows := strings.Split(strings.TrimRight(text, "\n"), "\n")
	l := Level{W: -1, H: len(rows)}
	for i, r := range rows {
		if l.W < 0 {
			l.W = len(r)
		} else if len(r) != l.W {
			return Level{}, fmt.Errorf("row %d: width %d, want %d", i, len(r), l.W)
		}
	}
	if l.H == 0 || l.W < 0 {
		return Level{}, fmt.Errorf("empty level")
	}
	l.walls = make([]bool, l.W*l.H)
	l.goals = make([]bool, l.W*l.H)
	l.boxes = make([]bool, l.W*l.H)
	l.player = -1
	for y, r := range rows {
		for x, c := range r {
			i := y*l.W + x
			switch c {
			case '#':
				l.walls[i] = true
			case '@':
				if l.player >= 0 {
					return Level{}, fmt.Errorf("row %d col %d: second player", y, x)
				}
				l.player = i
			case '+':
				if l.player >= 0 {
					return Level{}, fmt.Errorf("row %d col %d: second player", y, x)
				}
				l.player = i
				l.goals[i] = true
			case '$':
				l.boxes[i] = true
			case '*':
				l.boxes[i] = true
				l.goals[i] = true
			case '.':
				l.goals[i] = true
			case ' ':
				// floor
			default:
				return Level{}, fmt.Errorf("row %d col %d: unknown character %q", y, x, c)
			}
		}
	}
	if l.player < 0 {
		return Level{}, fmt.Errorf("no player")
	}
	return l, nil
}

// IsWall reports whether cell i (y*W+x) is a wall.
func (l Level) IsWall(i int) bool { return l.walls[i] }

// IsGoal reports whether cell i is a goal.
func (l Level) IsGoal(i int) bool { return l.goals[i] }

// Player returns the player's starting cell.
func (l Level) Player() int { return l.player }

// BoxCount returns how many boxes the level starts with.
func (l Level) BoxCount() int {
	n := 0
	for _, b := range l.boxes {
		if b {
			n++
		}
	}
	return n
}

// GoalCount returns how many goals the level has.
func (l Level) GoalCount() int {
	n := 0
	for _, g := range l.goals {
		if g {
			n++
		}
	}
	return n
}

// Boxes returns the box cells in ascending order.
func (l Level) Boxes() []int {
	var out []int
	for i, b := range l.boxes {
		if b {
			out = append(out, i)
		}
	}
	return out
}

// Closed reports whether the level is closed by walls: walking from the
// player over floors and goals (the square outside the board counts as
// open) never leaves the board. A level that is not closed lets the
// player reach its border.
func (l Level) Closed() bool {
	seen := make([]bool, l.W*l.H)
	stack := []int{l.player}
	seen[l.player] = true
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		y, x := i/l.W, i%l.W
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			ny, nx := y+d[0], x+d[1]
			if ny < 0 || ny >= l.H || nx < 0 || nx >= l.W {
				return false // walked off the board: not closed
			}
			j := ny*l.W + nx
			if l.walls[j] || seen[j] {
				continue
			}
			seen[j] = true
			stack = append(stack, j)
		}
	}
	return true
}

// State is one play of a level: box positions, player position, the move
// and push counters and the undo history.
type State struct {
	level   Level
	boxes   []bool
	player  int
	moves   int
	pushes  int
	history []undoStep
}

type undoStep struct {
	player int
	box    int // the pushed box's position before the move, or -1
}

// NewState returns a fresh State for l.
func NewState(l Level) *State {
	return &State{
		level:  l,
		boxes:  append([]bool(nil), l.boxes...),
		player: l.player,
	}
}

// Move moves the player one square in direction d. Walking into a box
// pushes it one square when the square behind is free floor or goal.
// It returns false — counting no move — when the move is into a wall or
// a push is into a wall or another box; a blocked move changes nothing.
func (s *State) Move(d Dir) bool {
	dy, dx := deltas[d][0], deltas[d][1]
	ny, nx := s.player/s.level.W+dy, s.player%s.level.W+dx
	if ny < 0 || ny >= s.level.H || nx < 0 || nx >= s.level.W {
		return false
	}
	target := ny*s.level.W + nx
	if s.level.walls[target] {
		return false
	}
	box := -1
	if s.boxes[target] {
		by, bx := ny+dy, nx+dx
		if by < 0 || by >= s.level.H || bx < 0 || bx >= s.level.W {
			return false
		}
		behind := by*s.level.W + bx
		if s.level.walls[behind] || s.boxes[behind] {
			return false
		}
		s.boxes[target] = false
		s.boxes[behind] = true
		s.pushes++
		box = target
	}
	s.history = append(s.history, undoStep{player: s.player, box: box})
	s.player = target
	s.moves++
	return true
}

// Undo reverses the last move, the box with it when it was a push, and
// restores the counters. It returns false when there is nothing to undo.
func (s *State) Undo() bool {
	if len(s.history) == 0 {
		return false
	}
	step := s.history[len(s.history)-1]
	s.history = s.history[:len(s.history)-1]
	if step.box >= 0 {
		d := s.player - step.player // the direction the move went
		s.boxes[step.box] = true
		s.boxes[step.box+d] = false
	}
	s.player = step.player
	s.moves--
	if step.box >= 0 {
		s.pushes--
	}
	return true
}

// Solved reports whether every box is on a goal.
func (s *State) Solved() bool {
	for i, b := range s.boxes {
		if b && !s.level.goals[i] {
			return false
		}
	}
	return true
}

// Rows draws the current state with the standard Sokoban characters:
// '#' wall, '@' player, '+' player on goal, '$' box, '*' box on goal,
// '.' goal, space floor.
func (s *State) Rows() []string {
	rows := make([]string, 0, s.level.H)
	for y := 0; y < s.level.H; y++ {
		var b strings.Builder
		for x := 0; x < s.level.W; x++ {
			i := y*s.level.W + x
			switch {
			case s.level.walls[i]:
				b.WriteByte('#')
			case i == s.player:
				if s.level.goals[i] {
					b.WriteByte('+')
				} else {
					b.WriteByte('@')
				}
			case s.boxes[i]:
				if s.level.goals[i] {
					b.WriteByte('*')
				} else {
					b.WriteByte('$')
				}
			case s.level.goals[i]:
				b.WriteByte('.')
			default:
				b.WriteByte(' ')
			}
		}
		rows = append(rows, b.String())
	}
	return rows
}

// Moves returns how many moves have been counted since the level started.
func (s *State) Moves() int { return s.moves }

// Pushes returns how many pushes have been counted since the level started.
func (s *State) Pushes() int { return s.pushes }

// Boxes returns the current box cells in ascending order.
func (s *State) Boxes() []int {
	var out []int
	for i, b := range s.boxes {
		if b {
			out = append(out, i)
		}
	}
	return out
}

// Player returns the player's current cell.
func (s *State) Player() int { return s.player }

// DirFromLetter maps a Sokoban solution letter to a direction. Both cases
// are accepted ('l' and 'L' both mean left; upper case only marks that the
// move was a push, which the game works out itself).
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
