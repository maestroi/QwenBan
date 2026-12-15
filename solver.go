package main

import (
	"container/heap"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// RunSolve solves the first level of the file and prints its moves as one
// line (lowercase walk, uppercase push) — GOAL: solve reads one level from a
// standard Sokoban file.
func RunSolve(path string) error { return runSolve(path, os.Stdout) }

func runSolve(path string, out io.Writer) error {
	levels, err := ParseLevels(path)
	if err != nil {
		return err
	}
	moves, ok := Solve(levels[0])
	if !ok {
		return fmt.Errorf("%s: no solution", path)
	}
	fmt.Fprintln(out, moves)
	return nil
}

// Solve searches level text for a solution (A* over box+player states with
// corner-deadlock pruning) and returns the moves string — lowercase walk,
// uppercase push — and whether a solution exists.
func Solve(text string) (string, bool) {
	s, err := newSearch(text)
	if err != nil {
		return "", false
	}
	return s.search()
}

// Hint returns the box to push next from the current position (M7): the first
// push of a solution searched from the current board (g.Rows()), its row and
// column (from 1) and the push direction. ok is false when the position
// cannot be solved any more — a box frozen in a corner off a goal is detected
// without searching; a solved position has no push to give.
func Hint(g *Game) (row, col int, dir Direction, ok bool) {
	s, err := newSearch(strings.Join(g.Rows(), "\n"))
	if err != nil {
		return 0, 0, 0, false
	}
	for _, b := range s.boxes {
		if !s.goal[b] && s.cornerDead(b) {
			return 0, 0, 0, false // frozen off a goal: no solution
		}
	}
	moves, ok := s.search()
	if !ok {
		return 0, 0, 0, false
	}
	// The first push is the first upper-case move; every move before it is a
	// walk, so the pushed box sits one step past the player after those walks.
	px, py := s.px, s.py
	for i := 0; i < len(moves); i++ {
		d := dirOf(moves[i])
		dx, dy := d.delta()
		if moves[i] >= 'A' && moves[i] <= 'Z' {
			return py + dy + 1, px + dx + 1, d, true
		}
		px, py = px+dx, py+dy
	}
	return 0, 0, 0, false // solved: no push left
}

// dirOf maps a solution letter (upper case = push) to its direction.
func dirOf(ch byte) Direction {
	switch ch {
	case 'l', 'L':
		return DirLeft
	case 'u', 'U':
		return DirUp
	case 'r', 'R':
		return DirRight
	case 'd', 'D':
		return DirDown
	}
	return DirLeft
}

// search holds the static board (walls, goals) and the start state of one
// level; the search itself walks immutable sNode states.
type search struct {
	w, h       int
	wall, goal []bool // w*h, encoded y*w+x
	goals      []int  // encoded goal positions
	boxes      []int  // start boxes (sorted)
	px, py     int
	found      bool
}

func newSearch(text string) (*search, error) {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil, fmt.Errorf("empty level")
	}
	rows := strings.Split(text, "\n")
	w := len(rows[0])
	s := &search{w: w, h: len(rows), wall: make([]bool, w*len(rows)), goal: make([]bool, w*len(rows))}
	for y, line := range rows {
		if len(line) != w {
			return nil, fmt.Errorf("row %d is %d wide, want %d", y+1, len(line), w)
		}
		for x, c := range line {
			p := y*w + x
			switch c {
			case '#':
				s.wall[p] = true
			case '.':
				s.goal[p] = true
			case '*':
				s.goal[p] = true
				s.boxes = append(s.boxes, p)
			case '$':
				s.boxes = append(s.boxes, p)
			case '@':
				s.px, s.py, s.found = x, y, true
			case '+':
				s.goal[p] = true
				s.px, s.py, s.found = x, y, true
			case ' ':
			default:
				return nil, fmt.Errorf("bad cell %q", c)
			}
		}
	}
	if !s.found {
		return nil, fmt.Errorf("no player")
	}
	for p, on := range s.goal {
		if on {
			s.goals = append(s.goals, p)
		}
	}
	sort.Ints(s.boxes)
	return s, nil
}

// sNode is one immutable search state: sorted box positions and the player.
type sNode struct {
	boxes  []int
	px, py int
	g      int
	parent int
	move   byte // 'lurd' walk, uppercase push; unused on the start node
}

type qItem struct{ f, g, idx int }

type sHeap []qItem

func (h sHeap) Len() int { return len(h) }
func (h sHeap) Less(i, j int) bool {
	if h[i].f != h[j].f {
		return h[i].f < h[j].f
	}
	return h[i].g > h[j].g // deeper states first on ties
}
func (h sHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *sHeap) Push(x any)   { *h = append(*h, x.(qItem)) }
func (h *sHeap) Pop() any     { old := *h; n := len(old); it := old[n-1]; *h = old[:n-1]; return it }

func (s *search) search() (string, bool) {
	start := sNode{boxes: append([]int(nil), s.boxes...), px: s.px, py: s.py, parent: -1}
	nodes := []sNode{start}
	visited := map[string]int{stateKey(s.w, start.boxes, start.px, start.py): 0}
	var pq sHeap
	heap.Push(&pq, qItem{f: s.heur(start.boxes), g: 0, idx: 0})
	if s.solved(start.boxes) {
		return "", true
	}
	// Directions in l, u, r, d order so generated moves read left to right.
	dirs := [][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}}
	const letters = "lurd"
	for len(pq) > 0 {
		cur := heap.Pop(&pq).(qItem)
		nd := nodes[cur.idx]
		if nd.g > visited[stateKey(s.w, nd.boxes, nd.px, nd.py)] {
			continue // stale queue entry
		}
		for di, d := range dirs {
			nx, ny := nd.px+d[0], nd.py+d[1]
			if nx < 0 || ny < 0 || nx >= s.w || ny >= s.h || s.wall[ny*s.w+nx] {
				continue
			}
			np := ny*s.w + nx
			newBoxes := nd.boxes
			pushed := false
			if i := sort.SearchInts(nd.boxes, np); i < len(nd.boxes) && nd.boxes[i] == np {
				bx, by := nx+d[0], ny+d[1]
				if bx < 0 || by < 0 || bx >= s.w || by >= s.h || s.wall[by*s.w+bx] {
					continue // box against wall
				}
				bp := by*s.w + bx
				if j := sort.SearchInts(nd.boxes, bp); j < len(nd.boxes) && nd.boxes[j] == bp {
					continue // box behind box
				}
				if !s.goal[bp] && s.cornerDead(bp) {
					continue // dead square
				}
				newBoxes = append([]int(nil), nd.boxes...)
				newBoxes[i] = bp
				sort.Ints(newBoxes)
				pushed = true
			}
			child := sNode{boxes: newBoxes, px: nx, py: ny, g: nd.g + 1, parent: cur.idx}
			if pushed {
				child.move = letters[di] - 32 // uppercase = push
			} else {
				child.move = letters[di]
			}
			k := stateKey(s.w, child.boxes, nx, ny)
			if old, ok := visited[k]; ok && old <= child.g {
				continue
			}
			visited[k] = child.g
			nodes = append(nodes, child)
			idx := len(nodes) - 1
			if s.solved(child.boxes) {
				return reconstruct(nodes, idx), true
			}
			heap.Push(&pq, qItem{f: child.g + s.heur(child.boxes), g: child.g, idx: idx})
		}
	}
	return "", false
}

func stateKey(w int, boxes []int, px, py int) string {
	parts := make([]string, 0, len(boxes)+1)
	parts = append(parts, strconv.Itoa(py*w+px))
	for _, b := range boxes {
		parts = append(parts, strconv.Itoa(b))
	}
	return strings.Join(parts, ",")
}

// solved reports whether every goal cell holds a box.
func (s *search) solved(boxes []int) bool {
	for _, g := range s.goals {
		if i := sort.SearchInts(boxes, g); i >= len(boxes) || boxes[i] != g {
			return false
		}
	}
	return true
}

// cornerDead reports whether a box at p (not on a goal) is frozen against two
// perpendicular walls and can never move again.
func (s *search) cornerDead(p int) bool {
	x, y := p%s.w, p/s.w
	up := y == 0 || s.wall[(y-1)*s.w+x]
	down := y == s.h-1 || s.wall[(y+1)*s.w+x]
	left := x == 0 || s.wall[y*s.w+x-1]
	right := x == s.w-1 || s.wall[y*s.w+x+1]
	return (up || down) && (left || right)
}

// heur sums, per box, the Manhattan distance to its nearest goal: admissible,
// since every box's true cost is at least its nearest-goal distance.
func (s *search) heur(boxes []int) int {
	if len(s.goals) == 0 {
		return 0
	}
	total := 0
	for _, b := range boxes {
		bx, by := b%s.w, b/s.w
		best := -1
		for _, g := range s.goals {
			d := absInt(bx-g%s.w) + absInt(by-g/s.w)
			if best < 0 || d < best {
				best = d
			}
		}
		total += best
	}
	return total
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func reconstruct(nodes []sNode, idx int) string {
	var b []byte
	for ; idx >= 0 && nodes[idx].parent >= 0; idx = nodes[idx].parent {
		b = append(b, nodes[idx].move)
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
