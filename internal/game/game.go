// Package game implements the Sokoban rules on a rectangular board: moving
// the player, pushing boxes, undo, the solved test, the move/push counters
// and rendering in the standard characters. No I/O.
package game

import "fmt"

// Dir is one of the four move directions.
type Dir int

// The directions.
const (
	Up Dir = iota
	Down
	Left
	Right
)

// String returns the Sokoban Wiki solution letter of the direction: u, d, l
// or r.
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

// DirOf maps a solution letter to a direction. Upper case is accepted and
// means the same move (solutions write pushes upper case; the rules work out
// pushes themselves). It reports false for anything else.
func DirOf(c byte) (Dir, bool) {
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

// step is one recorded move, used by Undo.
type step struct {
	pr, pc int // player position before the move
	br, bc int // box position before the push, when pushed
	dr, dc int // move delta
	pushed bool
}

// Board is a Sokoban position: walls, goals, boxes and the player, with the
// counters and the undo stack.
type Board struct {
	h, w                int
	walls, goals, boxes []bool
	pr, pc              int
	moves, pushes       int
	stack               []step
}

// Load builds a board from rows written with the standard Sokoban
// characters: '#' wall, '@' player, '+' player on goal, '$' box,
// '*' box on goal, '.' goal and space floor. Rows are padded to the widest
// row with floor. It errors on an unknown character or a board without a
// player.
func Load(rows []string) (*Board, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty board")
	}
	w := 0
	for _, r := range rows {
		if len(r) > w {
			w = len(r)
		}
	}
	b := &Board{
		h:     len(rows),
		w:     w,
		walls: make([]bool, len(rows)*w),
		goals: make([]bool, len(rows)*w),
		boxes: make([]bool, len(rows)*w),
		pr:    -1,
	}
	for y, row := range rows {
		for x := 0; x < w; x++ {
			var c byte = ' '
			if x < len(row) {
				c = row[x]
			}
			i := y*b.w + x
			switch c {
			case '#':
				b.walls[i] = true
			case '@':
				b.pr, b.pc = y, x
			case '+':
				b.goals[i] = true
				b.pr, b.pc = y, x
			case '$':
				b.boxes[i] = true
			case '*':
				b.boxes[i] = true
				b.goals[i] = true
			case '.':
				b.goals[i] = true
			case ' ':
			default:
				return nil, fmt.Errorf("bad character %q at row %d, column %d", c, y+1, x+1)
			}
		}
	}
	if b.pr < 0 {
		return nil, fmt.Errorf("board has no player")
	}
	return b, nil
}

// Move moves the player one square in direction d. Walking into a box
// pushes it one square when the square behind is floor or goal; a move into
// a wall, or a push into a wall or another box, does nothing. It reports
// whether the player moved and whether that move pushed a box.
func (b *Board) Move(d Dir) (moved, pushed bool) {
	dr, dc := 0, 0
	switch d {
	case Up:
		dr = -1
	case Down:
		dr = 1
	case Left:
		dc = -1
	case Right:
		dc = 1
	}
	nr, nc := b.pr+dr, b.pc+dc
	if !b.in(nr, nc) || b.walls[nr*b.w+nc] {
		return false, false
	}
	i := nr*b.w + nc
	if b.boxes[i] {
		kr, kc := nr+dr, nc+dc
		if !b.in(kr, kc) || b.walls[kr*b.w+kc] || b.boxes[kr*b.w+kc] {
			return false, false
		}
		b.stack = append(b.stack, step{b.pr, b.pc, nr, nc, dr, dc, true})
		b.boxes[i] = false
		b.boxes[kr*b.w+kc] = true
		b.pr, b.pc = nr, nc
		b.moves++
		b.pushes++
		return true, true
	}
	b.stack = append(b.stack, step{b.pr, b.pc, 0, 0, dr, dc, false})
	b.pr, b.pc = nr, nc
	b.moves++
	return true, false
}

// Undo reverts the last move, box included, and its counters. It reports
// whether there was anything to undo.
func (b *Board) Undo() bool {
	if len(b.stack) == 0 {
		return false
	}
	s := b.stack[len(b.stack)-1]
	b.stack = b.stack[:len(b.stack)-1]
	if s.pushed {
		kr := s.br + s.dr
		kc := s.bc + s.dc
		b.boxes[kr*b.w+kc] = false
		b.boxes[s.br*b.w+s.bc] = true
		b.pushes--
	}
	b.pr, b.pc = s.pr, s.pc
	b.moves--
	return true
}

// Solved reports whether every box is on a goal.
func (b Board) Solved() bool {
	for i := range b.boxes {
		if b.boxes[i] && !b.goals[i] {
			return false
		}
	}
	return true
}

// Counters returns the moves and pushes made since Load or the last reload.
func (b Board) Counters() (moves, pushes int) {
	return b.moves, b.pushes
}

// Render draws the board in the standard Sokoban characters: '#' wall, '@'
// player, '+' player on goal, '$' box, '*' box on goal, '.' goal, space
// floor.
func (b Board) Render() []string {
	out := make([]string, 0, b.h)
	for y := 0; y < b.h; y++ {
		row := make([]byte, 0, b.w)
		for x := 0; x < b.w; x++ {
			i := y*b.w + x
			switch {
			case y == b.pr && x == b.pc:
				if b.goals[i] {
					row = append(row, '+')
				} else {
					row = append(row, '@')
				}
			case b.walls[i]:
				row = append(row, '#')
			case b.boxes[i] && b.goals[i]:
				row = append(row, '*')
			case b.boxes[i]:
				row = append(row, '$')
			case b.goals[i]:
				row = append(row, '.')
			default:
				row = append(row, ' ')
			}
		}
		out = append(out, string(row))
	}
	return out
}

func (b *Board) in(y, x int) bool {
	return y >= 0 && y < b.h && x >= 0 && x < b.w
}

// Pos is a copy of a board's static layout and the player's square — what
// the solver works on, without counters or undo stack. Squares are indexed
// y*w+x.
type Pos struct {
	H, W                int
	Walls, Goals, Boxes []bool
	PR, PC              int
}

// Pos returns a copy of the position for solving.
func (b Board) Pos() Pos {
	p := Pos{H: b.h, W: b.w, PR: b.pr, PC: b.pc}
	p.Walls = append([]bool(nil), b.walls...)
	p.Goals = append([]bool(nil), b.goals...)
	p.Boxes = append([]bool(nil), b.boxes...)
	return p
}
