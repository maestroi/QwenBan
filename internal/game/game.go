// Package game holds the pure Sokoban rules: moving, pushing, undoing,
// restarting, the solved check and the board rendering. No I/O here, so
// everything is testable without a terminal.
package game

// Dir is one of the four directions.
type Dir int

// The four directions.
const (
	Up Dir = iota
	Down
	Left
	Right
)

// Delta returns the row/column step of the direction.
func (d Dir) Delta() (dr, dc int) {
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

type point struct{ r, c int }

type step struct {
	player point // player position before the move
	box    point // box position before the move; valid when pushed
	dir    Dir
	pushed bool
}

// State is one play of one level.
type State struct {
	rows    []string // the level as given to New, for Restart
	walls   [maxDim][maxDim]bool
	goals   [maxDim][maxDim]bool
	boxes   [maxDim][maxDim]bool
	w, h    int // board is h rows of w columns
	player  point
	moves   int
	pushes  int
	history []step
}

// maxDim is the largest board the game supports, in rows and columns.
const maxDim = 64

// New builds the state for a level given as its rows in Boxoban
// characters: # wall, @ player, + player on goal, $ box, * box on goal,
// . goal, space floor. It panics only on a malformed level (ragged or
// oversized rows, unknown character), which the levels package rules
// out.
func New(rows []string) *State {
	s := &State{rows: rows, h: len(rows)}
	if s.h == 0 || s.h > maxDim {
		panic("qwenban: level must have 1-64 rows")
	}
	s.w = len(rows[0])
	if s.w == 0 || s.w > maxDim {
		panic("qwenban: level rows must have 1-64 columns")
	}
	for r, row := range rows {
		if len(row) != s.w {
			panic("qwenban: ragged level rows")
		}
		for c := 0; c < s.w; c++ {
			switch row[c] {
			case '#':
				s.walls[r][c] = true
			case '.':
				s.goals[r][c] = true
			case '@':
				s.player = point{r, c}
			case '+':
				s.goals[r][c] = true
				s.player = point{r, c}
			case '$':
				s.boxes[r][c] = true
			case '*':
				s.boxes[r][c] = true
				s.goals[r][c] = true
			case ' ':
			default:
				panic("qwenban: bad level character " + string(row[c]))
			}
		}
	}
	return s
}

// Moves returns the number of moves made.
func (s *State) Moves() int { return s.moves }

// Pushes returns the number of pushes made.
func (s *State) Pushes() int { return s.pushes }

// Solved reports whether every box stands on a goal.
func (s *State) Solved() bool {
	for r := 0; r < s.h; r++ {
		for c := 0; c < s.w; c++ {
			if s.boxes[r][c] && !s.goals[r][c] {
				return false
			}
		}
	}
	return true
}

// Move moves the player one square in dir and pushes the box in front of
// it when the square behind that box is free floor or goal. It returns
// false and counts no move when the move is blocked (wall, or a box with
// no room behind it).
func (s *State) Move(dir Dir) bool {
	dr, dc := dir.Delta()
	tr, tc := s.player.r+dr, s.player.c+dc
	if !s.inside(tr, tc) || s.walls[tr][tc] {
		return false
	}
	if s.boxes[tr][tc] {
		br, bc := tr+dr, tc+dc
		if !s.inside(br, bc) || s.walls[br][bc] || s.boxes[br][bc] {
			return false
		}
		s.history = append(s.history, step{player: s.player, box: point{tr, tc}, dir: dir, pushed: true})
		s.boxes[tr][tc] = false
		s.boxes[br][bc] = true
		s.pushes++
	} else {
		s.history = append(s.history, step{player: s.player, dir: dir})
	}
	s.player = point{tr, tc}
	s.moves++
	return true
}

// Undo undoes the last move; a push is undone together with its box. It
// returns false when there is nothing to undo.
func (s *State) Undo() bool {
	if len(s.history) == 0 {
		return false
	}
	st := s.history[len(s.history)-1]
	s.history = s.history[:len(s.history)-1]
	if st.pushed {
		dr, dc := st.dir.Delta()
		s.boxes[st.box.r+dr][st.box.c+dc] = false
		s.boxes[st.box.r][st.box.c] = true
		s.pushes--
	}
	s.player = st.player
	s.moves--
	return true
}

// Restart resets the level to its start: player and boxes back,
// counters and history cleared. It works after the level is solved.
func (s *State) Restart() {
	*s = *New(s.rows)
}

// Render draws the board with the standard Sokoban characters: # wall,
// @ player, + player on goal, $ box, * box on goal, . goal, space floor.
func (s *State) Render() []string {
	out := make([]string, s.h)
	for r := 0; r < s.h; r++ {
		row := make([]byte, s.w)
		for c := 0; c < s.w; c++ {
			switch {
			case s.walls[r][c]:
				row[c] = '#'
			case s.boxes[r][c]:
				row[c] = '$'
				if s.goals[r][c] {
					row[c] = '*'
				}
			case r == s.player.r && c == s.player.c:
				row[c] = '@'
				if s.goals[r][c] {
					row[c] = '+'
				}
			case s.goals[r][c]:
				row[c] = '.'
			default:
				row[c] = ' '
			}
		}
		out[r] = string(row)
	}
	return out
}

func (s *State) inside(r, c int) bool {
	return r >= 0 && r < s.h && c >= 0 && c < s.w
}

// Board is one Sokoban board as flat slices, indexed r*W+c: the walls,
// the goals, the boxes where they stand now and the player's square.
// It is the solver's view of a position.
type Board struct {
	W, H   int
	Walls  []bool
	Goals  []bool
	Boxes  []bool
	Player int // r*W+c of the player
}

// Board returns the level's walls and goals and the boxes and player
// as they stand now, in the flat form the solver works on.
func (s *State) Board() Board {
	n := s.w * s.h
	b := Board{W: s.w, H: s.h, Walls: make([]bool, n), Goals: make([]bool, n), Boxes: make([]bool, n), Player: s.player.r*s.w + s.player.c}
	for r := 0; r < s.h; r++ {
		for c := 0; c < s.w; c++ {
			i := r*s.w + c
			b.Walls[i] = s.walls[r][c]
			b.Goals[i] = s.goals[r][c]
			b.Boxes[i] = s.boxes[r][c]
		}
	}
	return b
}
