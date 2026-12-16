// Package solver finds Sokoban solutions with the program's own search:
// A* over box placements (the player stands for its whole reachable
// region), guided by a min-cost box-to-goal matching and pruned with
// corner and freeze deadlocks. Standard library only; no external solver.
package solver

import (
	"sort"

	"qwenban/game"
)

// Step is one move of a solution: a direction, whether it pushes a box,
// and the cell of the box pushed (-1 for a walk).
type Step struct {
	Dir  game.Dir
	Push bool
	Box  int
}

// Letters renders steps as solution letters: l u r d, upper case for a
// push.
func Letters(steps []Step) string {
	out := make([]byte, 0, len(steps))
	for _, s := range steps {
		l := s.Dir.String()
		if s.Push {
			l = up(l)
		}
		out = append(out, l...)
	}
	return string(out)
}

func up(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

// deltas steps the board for the four directions, in game.Up..Right
// order (u d l r).
var deltas = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// NewBoard parses rows into the solver's view (game.NewState fixes the
// characters and the errors).
func NewBoard(rows []string) (game.View, error) {
	st, err := game.NewState(rows)
	if err != nil {
		return game.View{}, err
	}
	return st.View(), nil
}

// Solve returns the steps that solve v, and true. When no sequence of
// moves solves it — the search exhausted every reachable position — it
// returns nil and false.
func Solve(v game.View) ([]Step, bool) {
	s := &search{v: v}
	s.prepare()
	return s.run()
}

// search holds the board plus scratch arrays reused across the search.
type search struct {
	v      game.View
	n      int
	goals  []int
	dead   []bool  // cells a box standing on can never reach a goal
	dist   [][]int // per goal: BFS distance over floor, boxes ignored
	boxAt  []bool  // scratch: cell holds a box of the state being checked
	nodeAt []bool  // scratch: cell in the expanded node's player region
	seen   []int32 // scratch: freeze-recursion stamps
	reach  []int32 // scratch: player-region stamps
	queue  []int   // scratch: BFS/flood queue
	stamp  int32
}

func (s *search) prepare() {
	s.n = s.v.W * s.v.H
	s.dead = make([]bool, s.n)
	for i := 0; i < s.n; i++ {
		if s.v.Walls[i] || s.v.Goals[i] {
			continue
		}
		r, c := i/s.v.W, i%s.v.W
		vert := s.wallAt(i-s.v.W, r-1 < 0) || s.wallAt(i+s.v.W, r+1 >= s.v.H)
		horiz := s.wallAt(i-1, c-1 < 0) || s.wallAt(i+1, c+1 >= s.v.W)
		s.dead[i] = vert && horiz
	}
	s.goals = nil
	for i, g := range s.v.Goals {
		if g {
			s.goals = append(s.goals, i)
		}
	}
	sort.Ints(s.goals)
	s.dist = make([][]int, len(s.goals))
	for j, g := range s.goals {
		s.dist[j] = s.bfs(g, nil)
	}
	s.boxAt = make([]bool, s.n)
	s.nodeAt = make([]bool, s.n)
	s.seen = make([]int32, s.n)
	s.reach = make([]int32, s.n)
}

// wallAt reports whether cell i is a wall; offBoard marks a cell outside
// the rows (always a wall).
func (s *search) wallAt(i int, offBoard bool) bool {
	if offBoard || i < 0 || i >= s.n {
		return true
	}
	return s.v.Walls[i]
}

// bfs walks the floor (boxes ignored) from start and returns the
// distance to every cell, -1 when unreachable. block, when given, marks
// cells to stay out.
func (s *search) bfs(start int, block []bool) []int {
	d := make([]int, s.n)
	for i := range d {
		d[i] = -1
	}
	q := s.queue[:0]
	d[start] = 0
	q = append(q, start)
	for len(q) > 0 {
		x := q[0]
		q = q[1:]
		for _, d2 := range deltas {
			r, c := x/s.v.W+d2[0], x%s.v.W+d2[1]
			if r < 0 || r >= s.v.H || c < 0 || c >= s.v.W {
				continue
			}
			y := r*s.v.W + c
			if s.v.Walls[y] || d[y] >= 0 || (block != nil && block[y]) {
				continue
			}
			d[y] = d[x] + 1
			q = append(q, y)
		}
	}
	s.queue = q[:0]
	return d
}

// heuristic is the least total distance a matching gives the boxes to
// the goals; ok is false when no matching avoids an unreachable pair.
func (s *search) heuristic(boxes []int) (int, bool) {
	n := len(boxes)
	if n != len(s.goals) {
		return 0, false
	}
	const big = 1 << 28
	a := make([][]int, n)
	for i, b := range boxes {
		a[i] = make([]int, n)
		for j := range s.goals {
			d := s.dist[j][b]
			if d < 0 {
				a[i][j] = big
			} else {
				a[i][j] = d
			}
		}
	}
	cost, ok := hungarian(a, n)
	if !ok || cost >= big {
		return 0, false
	}
	return cost, true
}

// hungarian solves the min-cost assignment of rows to columns of a
// (n×n) cost matrix (the e-maxx algorithm); ok is false when the optimal
// assignment cannot be completed with finite costs.
func hungarian(a [][]int, n int) (int, bool) {
	const big = 1 << 28
	u := make([]int, n+1)
	v := make([]int, n+1)
	p := make([]int, n+1)
	way := make([]int, n+1)
	minv := make([]int, n+1)
	used := make([]bool, n+1)
	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		for k := range minv {
			minv[k] = big * 2
		}
		for k := range used {
			used[k] = false
		}
		for {
			used[j0] = true
			i0 := p[j0]
			delta := big * 2
			j1 := -1
			for j := 1; j <= n; j++ {
				if used[j] {
					continue
				}
				cur := a[i0-1][j-1] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
			}
			for j := 0; j <= n; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if p[j0] == 0 {
				break
			}
		}
		for j0 != 0 {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
		}
	}
	cost := 0
	for j := 1; j <= n; j++ {
		cost += a[p[j]-1][j-1]
	}
	return cost, cost < big
}

// setBoxes marks the scratch box array for boxes.
func (s *search) setBoxes(boxes []int) {
	for i := range s.boxAt {
		s.boxAt[i] = false
	}
	for _, b := range boxes {
		s.boxAt[b] = true
	}
}

// frozen reports whether a box cannot move at all: walls or frozen boxes
// block one side of the vertical axis and one side of the horizontal one
// (a move in a direction needs both its cells free). A box met while it
// is already on the recursion stack counts as a wall, so a ring of boxes
// freezes them all; the mark is cleared when the call returns, so boxes
// checked one after another never see each other's marks.
func (s *search) frozen(box int) bool {
	if s.seen[box] == s.stamp {
		return true
	}
	s.seen[box] = s.stamp
	defer func() { s.seen[box] = 0 }()
	r, c := box/s.v.W, box%s.v.W
	vert := s.blocked(box-s.v.W, r-1 >= 0) || s.blocked(box+s.v.W, r+1 < s.v.H)
	horiz := s.sideBlocked(box, c-1 >= 0, -1) || s.sideBlocked(box, c+1 < s.v.W, 1)
	return vert && horiz
}

// blocked reports whether cell i stops a box: off-board, wall, or a
// frozen box.
func (s *search) blocked(i int, onBoard bool) bool {
	if !onBoard || i < 0 || i >= s.n || s.v.Walls[i] {
		return true
	}
	if s.boxAt[i] {
		return s.frozen(i)
	}
	return false
}

// sideBlocked reports whether the cell left (dc -1) or right (dc 1) of
// box stops a box; across a row edge it is off-board, so a wall.
func (s *search) sideBlocked(box int, sameRow bool, dc int) bool {
	if !sameRow {
		return true
	}
	i := box + dc
	if s.v.Walls[i] {
		return true
	}
	if s.boxAt[i] {
		return s.frozen(i)
	}
	return false
}

// deadlock reports whether a box stands somewhere it can never reach a
// goal: a corner cell, or frozen off a goal.
func (s *search) deadlock(boxes []int) bool {
	s.setBoxes(boxes)
	s.stamp++
	for _, b := range boxes {
		if s.v.Goals[b] {
			continue
		}
		if s.dead[b] || s.frozen(b) {
			return true
		}
	}
	return false
}

// region floods the cells the player reaches from player (boxes block)
// and returns the smallest, the state's canonical player position.
func (s *search) region(player int, boxes []int) int {
	s.setBoxes(boxes)
	s.stamp++
	s.reach[player] = s.stamp
	rep := player
	q := s.queue[:0]
	q = append(q, player)
	for len(q) > 0 {
		x := q[0]
		q = q[1:]
		if x < rep {
			rep = x
		}
		r, c := x/s.v.W, x%s.v.W
		for _, d := range deltas {
			rr, cc := r+d[0], c+d[1]
			if rr < 0 || rr >= s.v.H || cc < 0 || cc >= s.v.W {
				continue
			}
			y := rr*s.v.W + cc
			if s.v.Walls[y] || s.boxAt[y] || s.reach[y] == s.stamp {
				continue
			}
			s.reach[y] = s.stamp
			q = append(q, y)
		}
	}
	s.queue = q[:0]
	return rep
}

// inRegion reports whether cell x is reachable by the player in the
// region flooded last with stamp st.
func (s *search) inRegion(x int, st int32) bool {
	return s.reach[x] == st
}

// node is one searched position: the boxes, the player's cell and the
// region's smallest cell, the cost so far and its estimate, and the push
// that led here.
type node struct {
	boxes  []int
	player int
	rep    int
	g, f   int
	parent int
	step   Step
}

func (s *search) key(boxes []int, rep int) string {
	b := make([]byte, 0, 2*(len(boxes)+1))
	for _, x := range boxes {
		b = append(b, byte(x), byte(x>>8))
	}
	b = append(b, byte(rep), byte(rep>>8))
	return string(b)
}

func (s *search) solved(boxes []int) bool {
	for _, b := range boxes {
		if !s.v.Goals[b] {
			return false
		}
	}
	return true
}

// hasBox reports whether x is one of the (sorted) box cells.
func hasBox(boxes []int, x int) bool {
	i := sort.SearchInts(boxes, x)
	return i < len(boxes) && boxes[i] == x
}

// run searches from the board's start; nil, false when exhausted.
func (s *search) run() ([]Step, bool) {
	boxes0 := append([]int(nil), s.v.Boxes...)
	sort.Ints(boxes0)
	if s.solved(boxes0) {
		return nil, true
	}
	h0, ok := s.heuristic(boxes0)
	if !ok {
		return nil, false
	}
	nodes := []*node{{boxes: boxes0, player: s.v.Player, g: 0, f: h0, parent: -1}}
	closed := map[string]bool{s.key(boxes0, s.region(s.v.Player, boxes0)): true}
	h := &nodeHeap{}
	h.push(nodeItem{f: h0, idx: 0})
	for h.len() > 0 {
		it := h.pop()
		n := nodes[it.idx]
		// Flood the player's region once per expanded node and snapshot
		// its membership: the successor floods below stamp over reach.
		s.region(n.player, n.boxes)
		nst := s.stamp
		for i := range s.nodeAt {
			s.nodeAt[i] = s.reach[i] == nst
		}
		for bi, b := range n.boxes {
			for d, dl := range deltas {
				r, c := b/s.v.W+dl[0], b%s.v.W+dl[1]
				to := -1
				if r >= 0 && r < s.v.H && c >= 0 && c < s.v.W && !s.v.Walls[r*s.v.W+c] {
					to = r*s.v.W + c
				}
				fr, fc := b/s.v.W-dl[0], b%s.v.W-dl[1]
				from := -1
				if fr >= 0 && fr < s.v.H && fc >= 0 && fc < s.v.W {
					from = fr*s.v.W + fc
				}
				if to < 0 || from < 0 || s.v.Walls[to] || s.v.Walls[from] {

					continue
				}
				if hasBox(n.boxes, to) || hasBox(n.boxes, from) || !s.nodeAt[from] {

					continue
				}
				newBoxes := make([]int, len(n.boxes))
				copy(newBoxes, n.boxes)
				newBoxes[bi] = to
				sort.Ints(newBoxes)
				if s.dead[to] {

					continue
				}
				if s.deadlock(newBoxes) {

					continue
				}
				rep := s.region(b, newBoxes)
				hh, ok := s.heuristic(newBoxes)
				if !ok {

					continue
				}
				k := s.key(newBoxes, rep)
				if closed[k] {

					continue
				}
				closed[k] = true
				g := n.g + 1
				idx := len(nodes)
				nodes = append(nodes, &node{boxes: newBoxes, player: b, rep: rep, g: g, f: g + hh, parent: it.idx, step: Step{Dir: game.Dir(d), Push: true, Box: b}})
				h.push(nodeItem{f: g + hh, idx: idx})
				if s.solved(newBoxes) {
					return s.reconstruct(nodes, idx), true
				}
			}
		}
	}
	return nil, false
}

// reconstruct walks the parent chain back from the goal node and expands
// every push with the walking moves that set the player up.
func (s *search) reconstruct(nodes []*node, last int) []Step {
	pushes := make([]Step, 0, 8)
	for i := last; i >= 0 && nodes[i].parent >= 0; i = nodes[i].parent {
		pushes = append(pushes, nodes[i].step)
	}
	// reverse into start-to-goal order
	for i, j := 0, len(pushes)-1; i < j; i, j = i+1, j-1 {
		pushes[i], pushes[j] = pushes[j], pushes[i]
	}
	var out []Step
	cur := s.v.Player
	boxes := make(map[int]bool, len(s.v.Boxes))
	for _, b := range s.v.Boxes {
		boxes[b] = true
	}
	for _, p := range pushes {
		dl := deltas[p.Dir]
		dr, dc := dl[0], dl[1]
		from := p.Box - dr*s.v.W - dc
		for _, d := range s.walk(cur, from, boxes) {
			out = append(out, Step{Dir: d})
		}
		out = append(out, p)
		delete(boxes, p.Box)
		boxes[p.Box+dr*s.v.W+dc] = true
		cur = p.Box
	}
	return out
}

// walk returns the moves from a to b over floor and free cells (the box
// set blocks); nil when a is b or no path exists.
func (s *search) walk(a, b int, boxes map[int]bool) []game.Dir {
	if a == b {
		return nil
	}
	prev := make([]int, s.n)
	for i := range prev {
		prev[i] = -2
	}
	pdir := make([]game.Dir, s.n)
	q := s.queue[:0]
	prev[a] = -1
	q = append(q, a)
	for len(q) > 0 && prev[b] == -2 {
		x := q[0]
		q = q[1:]
		r, c := x/s.v.W, x%s.v.W
		for d, dl := range deltas {
			rr, cc := r+dl[0], c+dl[1]
			if rr < 0 || rr >= s.v.H || cc < 0 || cc >= s.v.W {
				continue
			}
			y := rr*s.v.W + cc
			if s.v.Walls[y] || boxes[y] || prev[y] != -2 {
				continue
			}
			prev[y] = x
			pdir[y] = game.Dir(d)
			q = append(q, y)
		}
	}
	s.queue = q[:0]
	if prev[b] == -2 {
		return nil
	}
	var out []game.Dir
	for x := b; prev[x] != -1; x = prev[x] {
		out = append(out, pdir[x])
	}
	// reverse into start-to-goal order
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// nodeItem orders the open set by estimate, then by insertion.
type nodeItem struct {
	f   int
	idx int
	seq int
}

type nodeHeap struct {
	items []nodeItem
	seq   int
}

func (h *nodeHeap) len() int { return len(h.items) }

func (h *nodeHeap) push(it nodeItem) {
	it.seq = h.seq
	h.seq++
	h.items = append(h.items, it)
	for i := len(h.items) - 1; i > 0; {
		p := (i - 1) / 2
		if !h.less(i, p) {
			break
		}
		h.items[i], h.items[p] = h.items[p], h.items[i]
		i = p
	}
}

func (h *nodeHeap) pop() nodeItem {
	top := h.items[0]
	last := len(h.items) - 1
	h.items[0] = h.items[last]
	h.items = h.items[:last]
	for i := 0; 2*i+1 < last; {
		c := 2*i + 1
		if c+1 < last && h.less(c+1, c) {
			c++
		}
		if !h.less(c, i) {
			break
		}
		h.items[i], h.items[c] = h.items[c], h.items[i]
		i = c
	}
	return top
}

func (h *nodeHeap) less(i, j int) bool {
	a, b := h.items[i], h.items[j]
	if a.f != b.f {
		return a.f < b.f
	}
	return a.seq < b.seq
}
