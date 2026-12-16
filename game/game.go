// Package game holds the Sokoban rules: board state, moves and pushes,
// undo, restart, the solved test and board rendering. It never touches
// the terminal.
package game

import (
	"fmt"
	"sort"
	"strings"
)

// Dir is one of the four movement directions.
type Dir int

// The four directions, in the order of the solution letters u d l r.
const (
	Up Dir = iota
	Down
	Left
	Right
)

// String names the direction as its lower-case solution letter.
func (d Dir) String() string {
	switch d {
	case Up:
		return "u"
	case Down:
		return "d"
	case Left:
		return "l"
	case Right:
		return "r"
	}
	return "?"
}

// delta returns the row and column step for d.
func (d Dir) delta() (int, int) {
	switch d {
	case Up:
		return -1, 0
	case Down:
		return 1, 0
	case Left:
		return 0, -1
	case Right:
		return 0, 1
	}
	return 0, 0
}

// snapshot is one undoable state: the board and the counters before a move.
type snapshot struct {
	player int
	boxes  []bool
	moves  int
	pushes int
}

// State is one level in play. Cells are indexed r*w+c.
type State struct {
	w, h    int
	walls   []bool
	goals   []bool
	boxes   []bool
	player  int
	moves   int
	pushes  int
	initial snapshot
	history []snapshot
}

// NewState parses rows written with the standard Sokoban characters
// (# wall, @ player, + player on goal, $ box, * box on goal, . goal,
// space floor) into a playable state. It errors on ragged rows, unknown
// characters, no player, no boxes or no goals.
func NewState(rows []string) (State, error) {
	if len(rows) == 0 {
		return State{}, fmt.Errorf("empty board")
	}
	h := len(rows)
	w := len(rows[0])
	if w == 0 {
		return State{}, fmt.Errorf("empty board row")
	}
	s := State{
		w:     w,
		h:     h,
		walls: make([]bool, w*h),
		goals: make([]bool, w*h),
		boxes: make([]bool, w*h),
	}
	s.player = -1
	for r, row := range rows {
		if len(row) != w {
			return State{}, fmt.Errorf("row %d has %d cells, want %d", r, len(row), w)
		}
		for c, ch := range row {
			i := r*w + c
			switch ch {
			case '#':
				s.walls[i] = true
			case '.':
				s.goals[i] = true
			case '$':
				s.boxes[i] = true
			case '*':
				s.boxes[i] = true
				s.goals[i] = true
			case '@':
				if s.player >= 0 {
					return State{}, fmt.Errorf("more than one player")
				}
				s.player = i
			case '+':
				if s.player >= 0 {
					return State{}, fmt.Errorf("more than one player")
				}
				s.player = i
				s.goals[i] = true
			case ' ':
				// floor
			default:
				return State{}, fmt.Errorf("row %d: unknown character %q", r, ch)
			}
		}
	}
	if s.player < 0 {
		return State{}, fmt.Errorf("no player")
	}
	if !anyTrue(s.boxes) {
		return State{}, fmt.Errorf("no boxes")
	}
	if !anyTrue(s.goals) {
		return State{}, fmt.Errorf("no goals")
	}
	s.initial = snapshot{player: s.player, boxes: copyOf(s.boxes)}
	return s, nil
}

// View is a board the way the solver reads it: walls and goals as flags
// over r*w+c cells, the box cells sorted, and the player's cell.
type View struct {
	W, H   int
	Walls  []bool
	Goals  []bool
	Boxes  []int
	Player int
}

// View returns the state's board as the solver's input.
func (s State) View() View {
	boxes := make([]int, 0, 8)
	for i, b := range s.boxes {
		if b {
			boxes = append(boxes, i)
		}
	}
	sort.Ints(boxes)
	return View{W: s.w, H: s.h, Walls: s.walls, Goals: s.goals, Boxes: boxes, Player: s.player}
}

// idx maps a row and column to a cell index, or -1 when off the board.
func (s State) idx(r, c int) int {
	if r < 0 || r >= s.h || c < 0 || c >= s.w {
		return -1
	}
	return r*s.w + c
}

// Move steps the player one square in direction d, pushing the box in
// front of them when the square behind that box is free floor or goal.
// It reports false when the move is blocked — into a wall, or a push
// into a wall or another box — and then nothing changes and no move is
// counted.
func (s *State) Move(d Dir) bool {
	dr, dc := d.delta()
	pr, pc := s.player/s.w, s.player%s.w
	target := s.idx(pr+dr, pc+dc)
	if target < 0 || s.walls[target] {
		return false
	}
	beyond := -1
	if s.boxes[target] {
		beyond = s.idx(pr+2*dr, pc+2*dc)
		if beyond < 0 || s.walls[beyond] || s.boxes[beyond] {
			return false
		}
	}
	s.history = append(s.history, snapshot{
		player: s.player,
		boxes:  copyOf(s.boxes),
		moves:  s.moves,
		pushes: s.pushes,
	})
	if beyond >= 0 {
		s.boxes[target] = false
		s.boxes[beyond] = true
		s.pushes++
	}
	s.player = target
	s.moves++
	return true
}

// Undo restores the board and the counters to before the last move; a
// push is undone with its box. It reports false when there is nothing
// to undo.
func (s *State) Undo() bool {
	if len(s.history) == 0 {
		return false
	}
	sn := s.history[len(s.history)-1]
	s.history = s.history[:len(s.history)-1]
	s.player = sn.player
	s.boxes = sn.boxes
	s.moves = sn.moves
	s.pushes = sn.pushes
	return true
}

// Reset restarts the level from its initial board, clearing counters
// and undo history.
func (s *State) Reset() {
	s.player = s.initial.player
	s.boxes = copyOf(s.initial.boxes)
	s.moves = 0
	s.pushes = 0
	s.history = nil
}

// Solved reports whether every box stands on a goal.
func (s State) Solved() bool {
	for i, b := range s.boxes {
		if b && !s.goals[i] {
			return false
		}
	}
	return true
}

// Moves reports how many moves have been made since the start or last
// restart.
func (s State) Moves() int { return s.moves }

// Pushes reports how many of those moves pushed a box.
func (s State) Pushes() int { return s.pushes }

// Render draws the board with the standard Sokoban characters, one cell
// per square.
func (s State) Render() []string {
	out := make([]string, 0, s.h)
	var b strings.Builder
	for r := 0; r < s.h; r++ {
		b.Reset()
		for c := 0; c < s.w; c++ {
			i := r*s.w + c
			switch {
			case s.walls[i]:
				b.WriteByte('#')
			case s.boxes[i]:
				if s.goals[i] {
					b.WriteByte('*')
				} else {
					b.WriteByte('$')
				}
			case s.player == i:
				if s.goals[i] {
					b.WriteByte('+')
				} else {
					b.WriteByte('@')
				}
			case s.goals[i]:
				b.WriteByte('.')
			default:
				b.WriteByte(' ')
			}
		}
		out = append(out, b.String())
	}
	return out
}

// ParseMoves turns solution letters into directions: l u r d in either
// case, upper case marking a push the game works out itself. Any other
// character is an error.
func ParseMoves(s string) ([]Dir, error) {
	var out []Dir
	for _, ch := range s {
		var d Dir
		switch ch {
		case 'l', 'L':
			d = Left
		case 'u', 'U':
			d = Up
		case 'r', 'R':
			d = Right
		case 'd', 'D':
			d = Down
		default:
			return nil, fmt.Errorf("not a move: %q", ch)
		}
		out = append(out, d)
	}
	return out, nil
}

func anyTrue(b []bool) bool {
	for _, v := range b {
		if v {
			return true
		}
	}
	return false
}

func copyOf(b []bool) []bool {
	c := make([]bool, len(b))
	copy(c, b)
	return c
}
