// Package sokoban implements the rules of Sokoban: a board of walls, goals,
// boxes and a player; moves that push boxes when the square behind is free;
// undo, restart and the solved check. Pure logic: no terminal, no I/O.
package sokoban

import "fmt"

// Move is one of the four directions a player can step.
type Move int

// The four directions, named after the Sokoban solution letters u d l r.
const (
	Up Move = iota
	Down
	Left
	Right
)

// String returns the lower-case solution letter of the move.
func (m Move) String() string {
	switch m {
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

type pos struct{ r, c int }

// step is one recorded move, for undo.
type step struct {
	player  pos // player position before the move
	boxFrom pos // pushed box before the move (valid when pushed)
	boxTo   pos // pushed box after the move
	pushed  bool
	moves   int
	pushes  int
}

// Board is a Sokoban level in play: walls, goals, boxes, the player and the
// move and push counters, with a history for undo.
type Board struct {
	h, w   int
	wall   []bool
	goal   []bool
	box    []bool
	home   []bool // initial box positions, for restart
	player pos
	start  pos
	moves  int
	pushes int
	hist   []step
}

// New parses rows of standard Sokoban characters ('#', '@', '+', '$', '*',
// '.', ' ') into a Board. It returns an error if the rows are empty, ragged,
// hold an unknown character, or contain no player.
func New(rows []string) (*Board, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty level")
	}
	w := len(rows[0])
	for _, r := range rows {
		if len(r) != w {
			return nil, fmt.Errorf("ragged level")
		}
	}
	b := &Board{
		h: len(rows), w: w,
		wall: make([]bool, len(rows)*w),
		goal: make([]bool, len(rows)*w),
		box:  make([]bool, len(rows)*w),
		home: make([]bool, len(rows)*w),
	}
	found := false
	for r, row := range rows {
		for c, ch := range row {
			i := r*w + c
			switch ch {
			case '#':
				b.wall[i] = true
			case '.':
				b.goal[i] = true
			case '$':
				b.box[i], b.home[i] = true, true
			case '*':
				b.box[i], b.home[i], b.goal[i] = true, true, true
			case '@':
				if found {
					return nil, fmt.Errorf("more than one player")
				}
				b.player = pos{r, c}
				found = true
			case '+':
				if found {
					return nil, fmt.Errorf("more than one player")
				}
				b.goal[i] = true
				b.player = pos{r, c}
				found = true
			case ' ':
			default:
				return nil, fmt.Errorf("invalid level character %q", ch)
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("no player in level")
	}
	b.start = b.player
	return b, nil
}

// Moves returns how many moves have been made (a blocked move does not count).
func (b *Board) Moves() int { return b.moves }

// Pushes returns how many pushes have been made.
func (b *Board) Pushes() int { return b.pushes }

// Move steps the player one square in direction m. Walking into a box pushes
// it one square if the square behind is floor or goal; a move into a wall, or
// a push into a wall or another box, does nothing. It returns true if the
// move counted.
func (b *Board) Move(m Move) bool {
	dr, dc := 0, 0
	switch m {
	case Up:
		dr = -1
	case Down:
		dr = 1
	case Left:
		dc = -1
	case Right:
		dc = 1
	}
	t := pos{b.player.r + dr, b.player.c + dc}
	if !b.inside(t) || b.wall[t.r*b.w+t.c] {
		return false
	}
	st := step{player: b.player, moves: b.moves, pushes: b.pushes}
	if b.box[t.r*b.w+t.c] {
		beyond := pos{t.r + dr, t.c + dc}
		if !b.inside(beyond) || b.wall[beyond.r*b.w+beyond.c] || b.box[beyond.r*b.w+beyond.c] {
			return false
		}
		b.box[t.r*b.w+t.c] = false
		b.box[beyond.r*b.w+beyond.c] = true
		st.boxFrom, st.boxTo, st.pushed = t, beyond, true
		b.pushes++
	}
	b.player = t
	b.moves++
	b.hist = append(b.hist, st)
	return true
}

// Undo undoes the last move (a push is undone with the box) and restores the
// counters. It returns false if there is nothing to undo.
func (b *Board) Undo() bool {
	if len(b.hist) == 0 {
		return false
	}
	st := b.hist[len(b.hist)-1]
	b.hist = b.hist[:len(b.hist)-1]
	if st.pushed {
		b.box[st.boxTo.r*b.w+st.boxTo.c] = false
		b.box[st.boxFrom.r*b.w+st.boxFrom.c] = true
	}
	b.player = st.player
	b.moves, b.pushes = st.moves, st.pushes
	return true
}

// Restart resets the level to its start: boxes home, player at the start
// square, counters zero, history empty.
func (b *Board) Restart() {
	copy(b.box, b.home)
	b.player = b.start
	b.moves, b.pushes = 0, 0
	b.hist = b.hist[:0]
}

// Solved reports whether every box is on a goal.
func (b *Board) Solved() bool {
	for i := range b.box {
		if b.box[i] && !b.goal[i] {
			return false
		}
	}
	return true
}

// Rows renders the board with the standard Sokoban characters: '#' wall, '@'
// player, '+' player on goal, '$' box, '*' box on goal, '.' goal, ' ' floor.
func (b *Board) Rows() []string {
	out := make([]string, b.h)
	for r := 0; r < b.h; r++ {
		row := make([]byte, b.w)
		for c := 0; c < b.w; c++ {
			i := r*b.w + c
			switch {
			case b.wall[i]:
				row[c] = '#'
			case b.player.r == r && b.player.c == c:
				if b.goal[i] {
					row[c] = '+'
				} else {
					row[c] = '@'
				}
			case b.box[i]:
				if b.goal[i] {
					row[c] = '*'
				} else {
					row[c] = '$'
				}
			case b.goal[i]:
				row[c] = '.'
			default:
				row[c] = ' '
			}
		}
		out[r] = string(row)
	}
	return out
}

// ParseMoves reads a Sokoban solution string: the letters l u r d in either
// case (upper case marks a push; the game works out pushes itself). It
// returns an error on the first character that is not one of them.
func ParseMoves(s string) ([]Move, error) {
	var ms []Move
	for i, ch := range s {
		var m Move
		switch ch {
		case 'l', 'L':
			m = Left
		case 'u', 'U':
			m = Up
		case 'r', 'R':
			m = Right
		case 'd', 'D':
			m = Down
		default:
			return nil, fmt.Errorf("invalid move letter %q at position %d", ch, i)
		}
		ms = append(ms, m)
	}
	return ms, nil
}

func (b *Board) inside(p pos) bool {
	return p.r >= 0 && p.r < b.h && p.c >= 0 && p.c < b.w
}
