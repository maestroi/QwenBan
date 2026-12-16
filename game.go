package main

import "fmt"

// Dir is one of the four Sokoban directions.
type Dir int

// The four directions.
const (
	DirLeft Dir = iota
	DirUp
	DirRight
	DirDown
)

// parseDir maps a solution letter ('l','u','r','d', either case) to a
// direction. Upper case marks a push in solution notation, but the game
// works out pushes itself, so case is accepted and ignored.
func parseDir(c byte) (Dir, bool) {
	switch c {
	case 'l', 'L':
		return DirLeft, true
	case 'u', 'U':
		return DirUp, true
	case 'r', 'R':
		return DirRight, true
	case 'd', 'D':
		return DirDown, true
	}
	return 0, false
}

// delta returns the row and column step for the direction.
func (d Dir) delta() (int, int) {
	switch d {
	case DirLeft:
		return 0, -1
	case DirUp:
		return -1, 0
	case DirRight:
		return 0, 1
	case DirDown:
		return 1, 0
	}
	return 0, 0
}

type histEntry struct {
	row, col int // player cell before the move
	pushed   bool
}

// Board is the whole state of one Sokoban puzzle: walls, goals, boxes,
// the player and the history needed for undo. No I/O lives here.
type Board struct {
	rows, cols  int
	walls       []bool // rows*cols
	goals       []bool
	boxes       []bool
	player      int // cell index of the player
	startBoxes  []bool
	startPlayer int
	history     []histEntry
	moves       int
	pushes      int
}

// NewBoard builds a board from rows of Sokoban characters
// (# @ + $ * . space). All rows must have the same length; the board may be
// any size. It returns an error for malformed rows.
func NewBoard(rows []string) (*Board, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("board must have at least one row")
	}
	b := &Board{rows: len(rows), cols: len(rows[0])}
	if b.cols == 0 {
		return nil, fmt.Errorf("board rows must not be empty")
	}
	b.walls = make([]bool, b.rows*b.cols)
	b.goals = make([]bool, b.rows*b.cols)
	b.boxes = make([]bool, b.rows*b.cols)
	player := -1
	for r := 0; r < b.rows; r++ {
		if len(rows[r]) != b.cols {
			return nil, fmt.Errorf("row %d must have %d columns, got %d", r, b.cols, len(rows[r]))
		}
		for c := 0; c < b.cols; c++ {
			i := r*b.cols + c
			switch rows[r][c] {
			case '#':
				b.walls[i] = true
			case '@':
				if player >= 0 {
					return nil, fmt.Errorf("row %d: more than one player", r)
				}
				player = i
			case '+':
				if player >= 0 {
					return nil, fmt.Errorf("row %d: more than one player", r)
				}
				player = i
				b.goals[i] = true
			case '$':
				b.boxes[i] = true
			case '*':
				b.boxes[i] = true
				b.goals[i] = true
			case '.':
				b.goals[i] = true
			case ' ':
			default:
				return nil, fmt.Errorf("row %d: invalid character %q", r, rows[r][c])
			}
		}
	}
	if player < 0 {
		return nil, fmt.Errorf("board has no player")
	}
	b.player = player
	b.startBoxes = append([]bool(nil), b.boxes...)
	b.startPlayer = player
	return b, nil
}

func (b *Board) idx(r, c int) int { return r*b.cols + c }

func (b *Board) inBounds(r, c int) bool {
	return r >= 0 && r < b.rows && c >= 0 && c < b.cols
}

// Move walks the player one square in direction d, pushing the box ahead
// when the square behind it is free. It returns false when the move is
// blocked (into a wall, or a push into a wall or another box); a blocked
// move changes nothing and counts no move.
func (b *Board) Move(d Dir) bool {
	dr, dc := d.delta()
	r, c := b.player/b.cols, b.player%b.cols
	tr, tc := r+dr, c+dc
	if !b.inBounds(tr, tc) || b.walls[b.idx(tr, tc)] {
		return false
	}
	target := b.idx(tr, tc)
	if b.boxes[target] {
		br, bc := tr+dr, tc+dc
		if !b.inBounds(br, bc) || b.walls[b.idx(br, bc)] || b.boxes[b.idx(br, bc)] {
			return false
		}
		b.boxes[target] = false
		b.boxes[b.idx(br, bc)] = true
		b.history = append(b.history, histEntry{row: r, col: c, pushed: true})
		b.player = target
		b.pushes++
		b.moves++
		return true
	}
	b.history = append(b.history, histEntry{row: r, col: c, pushed: false})
	b.player = target
	b.moves++
	return true
}

// Undo reverses the last move, a push together with its box. It returns
// false when there is nothing to undo.
func (b *Board) Undo() bool {
	if len(b.history) == 0 {
		return false
	}
	e := b.history[len(b.history)-1]
	b.history = b.history[:len(b.history)-1]
	if e.pushed {
		// The push moved the player one step from the entry cell; the box
		// sits one step beyond the player's current cell.
		pr, pc := b.player/b.cols, b.player%b.cols
		dr, dc := pr-e.row, pc-e.col
		b.boxes[b.idx(pr+dr, pc+dc)] = false
		b.boxes[b.player] = true
		b.pushes--
	}
	b.player = b.idx(e.row, e.col)
	b.moves--
	return true
}

// Reset restores the level to its start: boxes, player, history, counters.
func (b *Board) Reset() {
	b.boxes = append([]bool(nil), b.startBoxes...)
	b.player = b.startPlayer
	b.history = nil
	b.moves = 0
	b.pushes = 0
}

// Solved reports whether every box stands on a goal.
func (b *Board) Solved() bool {
	for i := range b.boxes {
		if b.boxes[i] && !b.goals[i] {
			return false
		}
	}
	return true
}

// Draw renders the board with the standard Sokoban characters.
func (b *Board) Draw() []string {
	out := make([]string, 0, 10)
	for r := 0; r < b.rows; r++ {
		line := make([]byte, 0, b.cols)
		for c := 0; c < b.cols; c++ {
			i := b.idx(r, c)
			switch {
			case b.walls[i]:
				line = append(line, '#')
			case i == b.player:
				if b.goals[i] {
					line = append(line, '+')
				} else {
					line = append(line, '@')
				}
			case b.boxes[i] && b.goals[i]:
				line = append(line, '*')
			case b.boxes[i]:
				line = append(line, '$')
			case b.goals[i]:
				line = append(line, '.')
			default:
				line = append(line, ' ')
			}
		}
		out = append(out, string(line))
	}
	return out
}

// Moves returns the number of moves made since the start or last reset.
func (b *Board) Moves() int { return b.moves }

// Pushes returns the number of pushes made since the start or last reset.
func (b *Board) Pushes() int { return b.pushes }
