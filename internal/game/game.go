// Package game holds the pure Sokoban rules and state for one level: moves,
// pushes, undo, restart, solved test and counters. It does no I/O.
package game

import (
	"fmt"

	"qwenban/internal/levels"
)

const (
	size  = 10
	cells = size * size
)

type snapshot struct {
	boxes  [cells]bool
	player int
	moves  int
	pushes int
}

// State is the mutable state of one level.
type State struct {
	walls  [cells]bool
	goals  [cells]bool
	boxes  [cells]bool
	player int

	start  snapshot
	moves  int
	pushes int
	hist   []snapshot
}

// New builds a state from a level board.
func New(l levels.Level) *State {
	s := &State{}
	for r := 0; r < size; r++ {
		row := l[r]
		for c := 0; c < size; c++ {
			i := r*size + c
			var ch byte = ' '
			if c < len(row) {
				ch = row[c]
			}
			switch ch {
			case '#':
				s.walls[i] = true
			case '.':
				s.goals[i] = true
			case '@':
				s.player = i
			case '+':
				s.goals[i] = true
				s.player = i
			case '$':
				s.boxes[i] = true
			case '*':
				s.goals[i] = true
				s.boxes[i] = true
			}
		}
	}
	s.start = snapshot{boxes: s.boxes, player: s.player}
	return s
}

func inside(r, c int) bool {
	return r >= 0 && r < size && c >= 0 && c < size
}

func direction(letter byte) ([2]int, bool) {
	if letter >= 'A' && letter <= 'Z' {
		letter += 'a' - 'A'
	}
	switch letter {
	case 'u':
		return [2]int{-1, 0}, true
	case 'd':
		return [2]int{1, 0}, true
	case 'l':
		return [2]int{0, -1}, true
	case 'r':
		return [2]int{0, 1}, true
	}
	return [2]int{}, false
}

// Move applies one move letter (l, u, r or d, either case) and reports
// whether the board changed. Upper case is accepted as a push marker;
// pushes are worked out from the board. A blocked move does nothing and
// counts nothing. Any other letter is an error.
func (s *State) Move(letter byte) (bool, error) {
	dir, ok := direction(letter)
	if !ok {
		return false, fmt.Errorf("invalid move %q: moves are l, u, r or d", string(letter))
	}
	dr, dc := dir[0], dir[1]
	r, c := s.player/size, s.player%size
	nr, nc := r+dr, c+dc
	if !inside(nr, nc) {
		return false, nil
	}
	next := nr*size + nc
	if s.walls[next] {
		return false, nil
	}

	prev := snapshot{boxes: s.boxes, player: s.player, moves: s.moves, pushes: s.pushes}

	if s.boxes[next] {
		br, bc := nr+dr, nc+dc
		if !inside(br, bc) {
			return false, nil
		}
		behind := br*size + bc
		if s.walls[behind] || s.boxes[behind] {
			return false, nil
		}
		s.boxes[next] = false
		s.boxes[behind] = true
		s.pushes++
	}

	s.player = next
	s.moves++
	s.hist = append(s.hist, prev)
	return true, nil
}

// Undo reverts the last move, including any push. It returns false when
// there is nothing to undo.
func (s *State) Undo() bool {
	if len(s.hist) == 0 {
		return false
	}
	n := len(s.hist) - 1
	prev := s.hist[n]
	s.hist = s.hist[:n]
	s.boxes = prev.boxes
	s.player = prev.player
	s.moves = prev.moves
	s.pushes = prev.pushes
	return true
}

// Restart restores the level to its starting position and clears the
// move history and counters.
func (s *State) Restart() {
	s.boxes = s.start.boxes
	s.player = s.start.player
	s.moves = 0
	s.pushes = 0
	s.hist = nil
}

// Solved reports whether every box is on a goal.
func (s *State) Solved() bool {
	boxes := 0
	for i := 0; i < cells; i++ {
		if s.boxes[i] {
			boxes++
			if !s.goals[i] {
				return false
			}
		}
	}
	return boxes > 0
}

// Stats returns the number of moves and pushes made since the level started
// (or was last restarted).
func (s *State) Stats() (moves, pushes int) {
	return s.moves, s.pushes
}

// Rows renders the board as 10 rows of 10 standard characters.
func (s *State) Rows() [10]string {
	var rows [10]string
	for r := 0; r < size; r++ {
		var b [size]byte
		for c := 0; c < size; c++ {
			i := r*size + c
			switch {
			case s.walls[i]:
				b[c] = '#'
			case i == s.player && s.goals[i]:
				b[c] = '+'
			case i == s.player:
				b[c] = '@'
			case s.boxes[i] && s.goals[i]:
				b[c] = '*'
			case s.boxes[i]:
				b[c] = '$'
			case s.goals[i]:
				b[c] = '.'
			default:
				b[c] = ' '
			}
		}
		rows[r] = string(b[:])
	}
	return rows
}
