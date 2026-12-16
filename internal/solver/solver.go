// Package solver is the program's own Sokoban solver: an A* search over pushes
// (no external solver programs or libraries). It works on plain board
// snapshots, so it can solve a level from its start (`qwenban solve`) or from
// any position the player has reached (the `h` hint). Pruning: squares from
// which no box can ever reach a goal are precomputed and never entered;
// positions with a frozen box off a goal are dead and never entered; the
// heuristic is a minimum-cost assignment of boxes to goals over precomputed
// push distances, so it never overestimates. No solution means the position is
// unsolvable; the search is bounded and says so if it ever exceeds the bound.
package solver

import (
	"errors"
	"fmt"
	"sort"

	"qwenban/internal/sokoban"
)

// ErrNoSolution means the position cannot be solved from here.
var ErrNoSolution = errors.New("no solution")

// Step is one move of a solution: Dir, and for a push the box's square before
// the push (valid when Push is true).
type Step struct {
	Dir  sokoban.Dir
	Push bool
	Box  sokoban.Pos
}

// Solve returns the moves solving the board's position, as one step per move
// (upper case in the output marks the pushes). It returns ErrNoSolution when
// the position cannot be solved.
func Solve(b sokoban.Board) ([]Step, error) {
	s := &solver{b: b}
	s.precompute()
	return s.search()
}

// SolveRows parses rows in the standard characters and solves the level.
func SolveRows(rows string) ([]Step, error) {
	g, err := sokoban.NewLevel(rows)
	if err != nil {
		return nil, err
	}
	return Solve(g.Board())
}

const (
	inf    = 1 << 40
	maxExp = 3_000_000 // search bound; Boxoban puzzles stay far below it
)

type node struct {
	key    string // boxes + canonical player area
	g      int    // pushes so far
	f      int    // g + heuristic
	parent *node
	step   Step   // the push leading here
	walk   string // player's path to the push square (lower case)
	player int    // player's cell after the push
	boxes  []int  // sorted box cells
}

type solver struct {
	b     sokoban.Board
	live  []bool  // cells a box on can still reach a goal
	dist  [][]int // dist[cell][goal] = min pushes (inf = never)
	goals []int
}

func (s *solver) idx(r, c int) int { return r*s.b.W + c }

func (s *solver) onBoard(r, c int) bool {
	return r >= 0 && r < s.b.H && c >= 0 && c < s.b.W
}

// precompute marks the live cells (a box there can still reach a goal,
// ignoring the player) and the minimum push distance from every cell to every
// goal. A push of a box from x to the neighbour cu needs the player's cell
// 2x-cu free of walls; the reverse BFS from a goal finds every cell that can
// be pushed towards it, and its BFS level is the push distance to the goal.
func (s *solver) precompute() {
	n := s.b.H * s.b.W
	s.live = make([]bool, n)
	for i := 0; i < n; i++ {
		if s.b.Goal[i] {
			s.live[i] = true
			s.goals = append(s.goals, i)
		}
	}
	s.dist = make([][]int, n)
	for x := range s.dist {
		s.dist[x] = make([]int, len(s.goals))
		for j := range s.dist[x] {
			s.dist[x][j] = inf
		}
	}
	for gi, g := range s.goals {
		d := make([]int, n)
		for j := range d {
			d[j] = inf
		}
		d[g] = 0
		q := []int{g}
		for len(q) > 0 {
			cu := q[0]
			q = q[1:]
			rr, cc := cu/s.b.W, cu%s.b.W
			for _, d2 := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				nr, nc := rr+d2[0], cc+d2[1]
				if !s.onBoard(nr, nc) {
					continue
				}
				x := s.idx(nr, nc) // candidate predecessor box cell
				if s.b.Wall[x] || d[x] != inf {
					continue
				}
				pr, pc := 2*nr-rr, 2*nc-cc // player's cell for the push x -> cu
				if !s.onBoard(pr, pc) || s.b.Wall[s.idx(pr, pc)] {
					continue
				}
				d[x] = d[cu] + 1
				s.live[x] = true
				q = append(q, x)
			}
		}
		for x := 0; x < n; x++ {
			s.dist[x][gi] = d[x]
		}
	}
}

// heuristic is the minimum total pushes of the best assignment of boxes to
// goals (admissible: each box needs at least its distance to its goal).
func (s *solver) heuristic(boxes []int) (int, bool) {
	n := len(boxes)
	cost := make([][]int, n)
	for i, b := range boxes {
		cost[i] = s.dist[b]
	}
	return hungarian(cost)
}

func (s *solver) search() ([]Step, error) {
	boxes := make([]int, 0, len(s.b.Boxes))
	for _, p := range s.b.Boxes {
		boxes = append(boxes, s.idx(p.R, p.C))
	}
	sort.Ints(boxes)
	startPlayer := s.idx(s.b.Player.R, s.b.Player.C)

	if s.allOnGoals(boxes) {
		return nil, nil
	}
	h0, ok := s.heuristic(boxes)
	if !ok {
		return nil, ErrNoSolution
	}
	region0 := s.flood(startPlayer, boxes)
	start := &node{
		key:    key(boxes, region0),
		g:      0,
		f:      h0,
		player: startPlayer,
		boxes:  boxes,
	}
	if s.frozenOffGoal(boxes) {
		return nil, ErrNoSolution
	}

	best := map[string]int{start.key: 0}
	hp := &heap{}
	hp.push(start)
	expansions := 0
	for hp.len() > 0 {
		cur := hp.pop()
		if expansions++; expansions > maxExp {
			return nil, fmt.Errorf("solver: search exceeded %d expansions", maxExp)
		}
		if s.allOnGoals(cur.boxes) {
			return s.reconstruct(cur), nil
		}
		region := s.flood(cur.player, cur.boxes)
		boxSet := make(map[int]bool, len(cur.boxes))
		for _, b := range cur.boxes {
			boxSet[b] = true
		}
		for _, b := range cur.boxes {
			br, bc := b/s.b.W, b%s.b.W
			for di, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				// To push the box in direction d the player stands at b-d.
				pr, pc := br-d[0], bc-d[1]
				if !s.onBoard(pr, pc) {
					continue
				}
				pcell := s.idx(pr, pc)
				if !region[pcell] {
					continue
				}
				tr, tc := br+d[0], bc+d[1]
				if !s.onBoard(tr, tc) {
					continue
				}
				tcell := s.idx(tr, tc)
				if s.b.Wall[tcell] || boxSet[tcell] || !s.live[tcell] {
					continue
				}
				nboxes := make([]int, 0, len(cur.boxes))
				for _, x := range cur.boxes {
					if x != b {
						nboxes = append(nboxes, x)
					}
				}
				nboxes = append(nboxes, tcell)
				sort.Ints(nboxes)
				nplayer := b
				nregion := s.flood(nplayer, nboxes)
				k := key(nboxes, nregion)
				ng := cur.g + 1
				if old, ok := best[k]; ok && old <= ng {
					continue
				}
				best[k] = ng
				if s.frozenOffGoal(nboxes) {
					continue
				}
				h, ok := s.heuristic(nboxes)
				if !ok {
					continue // some box can no longer reach any goal
				}
				nn := &node{
					key:    k,
					g:      ng,
					f:      ng + h,
					parent: cur,
					step:   Step{Dir: sokoban.Dir(di), Push: true, Box: posOf(b, s.b.W)},
					walk:   s.walkPath(cur.player, pcell, boxSet),
					player: nplayer,
					boxes:  nboxes,
				}
				hp.push(nn)
			}
		}
	}
	return nil, ErrNoSolution
}

func posOf(i, w int) sokoban.Pos { return sokoban.Pos{R: i / w, C: i % w} }

func (s *solver) allOnGoals(boxes []int) bool {
	for _, b := range boxes {
		if !s.b.Goal[b] {
			return false
		}
	}
	return true
}

// flood returns the cells the player reaches from start with the given boxes.
func (s *solver) flood(start int, boxes []int) map[int]bool {
	boxSet := make(map[int]bool, len(boxes))
	for _, b := range boxes {
		boxSet[b] = true
	}
	seen := map[int]bool{start: true}
	q := []int{start}
	for len(q) > 0 {
		cu := q[0]
		q = q[1:]
		r, c := cu/s.b.W, cu%s.b.W
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nr, nc := r+d[0], c+d[1]
			if !s.onBoard(nr, nc) {
				continue
			}
			n := s.idx(nr, nc)
			if seen[n] || s.b.Wall[n] || boxSet[n] {
				continue
			}
			seen[n] = true
			q = append(q, n)
		}
	}
	return seen
}

// walkPath is the player's shortest path from a to b avoiding walls and boxes,
// as lower-case move letters.
func (s *solver) walkPath(a, b int, boxSet map[int]bool) string {
	if a == b {
		return ""
	}
	prev := map[int]int{a: -1}
	via := map[int][2]int{}
	q := []int{a}
	for len(q) > 0 {
		cu := q[0]
		q = q[1:]
		if cu == b {
			break
		}
		r, c := cu/s.b.W, cu%s.b.W
		for di, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nr, nc := r+d[0], c+d[1]
			if !s.onBoard(nr, nc) {
				continue
			}
			n := s.idx(nr, nc)
			if _, ok := prev[n]; ok || s.b.Wall[n] || boxSet[n] {
				continue
			}
			prev[n] = cu
			via[n] = [2]int{di, 0}
			q = append(q, n)
		}
	}
	var letters []byte
	for cur := b; prev[cur] != -1; cur = prev[cur] {
		letters = append(letters, dirLetter(via[cur][0]))
	}
	// reverse
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		letters[i], letters[j] = letters[j], letters[i]
	}
	return string(letters)
}

func dirLetter(di int) byte {
	return "udlr"[di]
}

// key encodes a state: the sorted boxes plus the canonical (lowest) cell of
// the player's reachable area.
func key(boxes []int, region map[int]bool) string {
	minCell := -1
	for c := range region {
		if minCell < 0 || c < minCell {
			minCell = c
		}
	}
	buf := make([]byte, 0, 2*len(boxes)+2)
	for _, b := range boxes {
		buf = append(buf, byte(b), byte(b>>8))
	}
	buf = append(buf, byte(minCell), byte(minCell>>8))
	return string(buf)
}

// frozenOffGoal reports whether any box is frozen (cannot move on either axis,
// walls and other frozen boxes blocking) while off a goal. The frozen set is
// the least fixpoint over walls and already-frozen boxes, so it never claims a
// box frozen that could move.
func (s *solver) frozenOffGoal(boxes []int) bool {
	frozen := make(map[int]bool, len(boxes))
	for {
		changed := false
		for _, b := range boxes {
			if frozen[b] {
				continue
			}
			if s.axisBlocked(b, 0, frozen) && s.axisBlocked(b, 1, frozen) {
				frozen[b] = true
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	for _, b := range boxes {
		if frozen[b] && !s.b.Goal[b] {
			return true
		}
	}
	return false
}

// axisBlocked reports whether both squares of one axis through b are walls or
// frozen boxes (axis 0 horizontal, 1 vertical). Off-board counts as wall.
func (s *solver) axisBlocked(b, axis int, frozen map[int]bool) bool {
	var n1, n2 int
	if axis == 0 {
		n1, n2 = b-1, b+1
	} else {
		n1, n2 = b-s.b.W, b+s.b.W
	}
	blocked := func(i int) bool {
		rr, cc := i/s.b.W, i%s.b.W
		if rr < 0 || rr >= s.b.H || cc < 0 || cc >= s.b.W {
			return true
		}
		return s.b.Wall[i] || frozen[i]
	}
	return blocked(n1) && blocked(n2)
}

// reconstruct walks the node chain back to the start and returns the moves.
func (s *solver) reconstruct(goal *node) []Step {
	var chain []*node
	for n := goal; n != nil; n = n.parent {
		chain = append(chain, n)
	}
	var steps []Step
	for i := len(chain) - 1; i >= 0; i-- {
		n := chain[i]
		for _, ch := range n.walk {
			steps = append(steps, Step{Dir: letterDir(byte(ch))})
		}
		if n.parent != nil {
			steps = append(steps, n.step)
		}
	}
	return steps
}

func letterDir(ch byte) sokoban.Dir {
	switch ch {
	case 'u':
		return sokoban.Up
	case 'd':
		return sokoban.Down
	case 'l':
		return sokoban.Left
	}
	return sokoban.Right
}

// Steps renders steps as solution letters: l u r d, upper case for pushes.
func Steps(steps []Step) string {
	var out []byte
	for _, st := range steps {
		ch := dirLetter(int(st.Dir))
		if st.Push {
			ch -= 32 // 'a' - 32 = 'A'
		}
		out = append(out, ch)
	}
	return string(out)
}

// hungarian solves the assignment problem: assign each row to a distinct
// column (rows <= columns), minimising the total cost; cost entries may be
// inf (forbidden). It reports false when no complete assignment exists.
func hungarian(cost [][]int) (int, bool) {
	n := len(cost)
	if n == 0 {
		return 0, true
	}
	m := len(cost[0])
	u := make([]int, n+1)
	v := make([]int, m+1)
	p := make([]int, m+1) // p[j] = row (1-based) assigned to column j
	way := make([]int, m+1)
	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]int, m+1)
		used := make([]bool, m+1)
		for j := range minv {
			minv[j] = inf
		}
		for {
			used[j0] = true
			i0 := p[j0]
			delta := inf
			j1 := 0
			for j := 1; j <= m; j++ {
				if used[j] {
					continue
				}
				cur := cost[i0-1][j-1] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
			}
			if delta >= inf {
				return 0, false // no augmenting path: infeasible
			}
			for j := 0; j <= m; j++ {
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
	total := 0
	for j := 1; j <= m; j++ {
		if p[j] != 0 {
			total += cost[p[j]-1][j-1]
		}
	}
	if total >= inf {
		return 0, false
	}
	return total, true
}

// heap is a min-heap of nodes ordered by f, then by larger g (deeper first).
type heap struct {
	nodes []*node
}

func (h *heap) len() int     { return len(h.nodes) }
func (h *heap) push(n *node) { h.nodes = append(h.nodes, n); h.up(len(h.nodes) - 1) }
func (h *heap) pop() *node {
	top := h.nodes[0]
	last := len(h.nodes) - 1
	h.nodes[0] = h.nodes[last]
	h.nodes = h.nodes[:last]
	if last > 0 {
		h.down(0)
	}
	return top
}

func better(a, b *node) bool {
	if a.f != b.f {
		return a.f < b.f
	}
	return a.g > b.g
}

func (h *heap) up(i int) {
	for i > 0 && better(h.nodes[i], h.nodes[(i-1)/2]) {
		h.nodes[i], h.nodes[(i-1)/2] = h.nodes[(i-1)/2], h.nodes[i]
		i = (i - 1) / 2
	}
}

func (h *heap) down(i int) {
	for {
		l, r, best := 2*i+1, 2*i+2, i
		if l < len(h.nodes) && better(h.nodes[l], h.nodes[best]) {
			best = l
		}
		if r < len(h.nodes) && better(h.nodes[r], h.nodes[best]) {
			best = r
		}
		if best == i {
			return
		}
		h.nodes[i], h.nodes[best] = h.nodes[best], h.nodes[i]
		i = best
	}
}
