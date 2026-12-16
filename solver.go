package main

import (
	"container/heap"
	"encoding/binary"
	"math"
	"sort"
	"strings"
)

// PushInfo names one push of a solution: the box's cell before the push
// and the direction it is pushed in.
type PushInfo struct {
	box int // cell index of the box before the push
	dir Dir
}

// SolveBoard finds a solution for a board from its current state: the
// standard Sokoban letters l u r d (walking moves lower case, pushes upper
// case) and the pushes that make up the line. The second result is nil and
// the first empty when the board is already solved; ok is false when the
// position cannot be solved. Solutions are valid, not necessarily shortest.
func SolveBoard(b *Board) (string, []PushInfo, bool) {
	s := newSolver(b)
	return s.search(b)
}

// solver holds the precomputed push graph data for one board.
type solver struct {
	rows, cols, n int
	walls         []bool
	goals         []bool
	good          []bool // cells a box can be pushed from until it reaches a goal
	minDist       []int  // pushes from the cell to the nearest goal, other boxes ignored
}

var allDirs = [4]Dir{DirLeft, DirUp, DirRight, DirDown}

func newSolver(b *Board) *solver {
	s := &solver{rows: b.rows, cols: b.cols, n: b.rows * b.cols}
	s.walls = append([]bool(nil), b.walls...)
	s.goals = append([]bool(nil), b.goals...)
	s.precompute()
	return s
}

// precompute fills good[] and minDist[] by a breadth-first search over the
// push graph: a box at c can be pushed to c+d when the target c+d and the
// player's standing cell c-d are both free. dist is the fewest pushes from
// each cell to one goal ignoring the other boxes; minDist is the best over
// the goals and good the cells that reach any goal at all.
func (s *solver) precompute() {
	const big = math.MaxInt32
	s.minDist = make([]int, s.n)
	for i := range s.minDist {
		s.minDist[i] = big
	}
	s.good = make([]bool, s.n)
	for g := 0; g < s.n; g++ {
		if !s.goals[g] {
			continue
		}
		dist := make([]int, s.n)
		for i := range dist {
			dist[i] = -1
		}
		dist[g] = 0
		s.good[g] = true
		q := []int{g}
		for len(q) > 0 {
			c := q[len(q)-1]
			q = q[:len(q)-1]
			r, col := c/s.cols, c%s.cols
			for _, d := range allDirs {
				dr, dc := d.delta()
				// The box stands one step back from c (at c-d) and is
				// pushed to c; the player stands at c-2d.
				tr, tc := r-dr, col-dc
				pr, pc := r-2*dr, col-2*dc
				if tr < 0 || tr >= s.rows || tc < 0 || tc >= s.cols {
					continue
				}
				if pr < 0 || pr >= s.rows || pc < 0 || pc >= s.cols {
					continue
				}
				i := tr*s.cols + tc
				p := pr*s.cols + pc
				if s.walls[i] || s.walls[p] || dist[i] >= 0 {
					continue
				}
				dist[i] = dist[c] + 1
				s.good[i] = true
				q = append(q, i)
			}
		}
		for i := 0; i < s.n; i++ {
			if dist[i] >= 0 && dist[i] < s.minDist[i] {
				s.minDist[i] = dist[i]
			}
		}
	}
}

// frozen reports whether the box at b cannot ever be moved again: every
// direction is blocked by a wall or by another frozen box (boxes under
// examination, prog, count as walls, which keeps cycles conservative).
func (s *solver) frozen(b int, boxSet, prog []bool) bool {
	prog[b] = true
	stuck := true
	r, c := b/s.cols, b%s.cols
	for _, d := range allDirs {
		dr, dc := d.delta()
		ar, ac := r+dr, c+dc // the cell the box would move to
		br, bc := r-dr, c-dc // the cell the player would stand on
		if ar < 0 || ar >= s.rows || ac < 0 || ac >= s.cols {
			continue
		}
		if br < 0 || br >= s.rows || bc < 0 || bc >= s.cols {
			continue
		}
		a := ar*s.cols + ac
		behind := br*s.cols + bc
		if s.walls[a] || s.walls[behind] {
			continue // this direction is blocked by a wall
		}
		if boxSet[a] && (prog[a] || s.frozen(a, boxSet, prog)) {
			continue // a frozen box (or one under examination) blocks ahead
		}
		if boxSet[behind] && (prog[behind] || s.frozen(behind, boxSet, prog)) {
			continue // a frozen box blocks the standing cell
		}
		stuck = false // this direction can be pushed
		break
	}
	prog[b] = false
	return stuck
}

// sqNode is one state of the push search: the sorted box cells, the
// canonical player cell (the smallest cell of the region the player can
// reach), the push that led here and the search data.
type sqNode struct {
	boxes  []int
	pcanon int
	g      int
	f      int
	parent *sqNode
	from   int // cell of the box that was pushed (-1 for the root)
	dir    Dir
	stand  int // cell the player stood on for that push
}

type sqHeap []*sqNode

func (pq sqHeap) Len() int { return len(pq) }
func (pq sqHeap) Less(i, j int) bool {
	if pq[i].f != pq[j].f {
		return pq[i].f < pq[j].f
	}
	return pq[i].g > pq[j].g // deeper states first on equal f
}
func (pq sqHeap) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }
func (pq *sqHeap) Push(x any)   { *pq = append(*pq, x.(*sqNode)) }
func (pq *sqHeap) Pop() any {
	old := *pq
	n := len(old)
	it := old[n-1]
	*pq = old[:n-1]
	return it
}

// search runs the A* over push states and returns the solution line and
// its pushes, or false when the position is lost.
func (s *solver) search(b *Board) (string, []PushInfo, bool) {
	big := math.MaxInt32
	boxes := make([]int, 0, 8)
	boxSet := make([]bool, s.n)
	for i := 0; i < s.n; i++ {
		if b.boxes[i] {
			boxes = append(boxes, i)
			boxSet[i] = true
		}
	}
	sort.Ints(boxes)
	if s.allOnGoals(boxes) {
		return "", nil, true
	}
	// A box that can never reach a goal, or is frozen off a goal, loses.
	prog := make([]bool, s.n)
	for _, i := range boxes {
		if s.minDist[i] >= big || (!s.goals[i] && s.frozen(i, boxSet, prog)) {
			return "", nil, false
		}
	}
	root := &sqNode{boxes: boxes, pcanon: s.canonical(b.player, boxSet), from: -1}
	root.f = root.g + s.heuristic(boxes)
	pq := &sqHeap{root}
	visited := map[string]int{s.key(boxes, root.pcanon): 0}
	seen := make([]bool, s.n)
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*sqNode)
		if visited[s.key(cur.boxes, cur.pcanon)] < cur.g {
			continue // a better state with the same key was popped before
		}
		if s.allOnGoals(cur.boxes) {
			return s.reconstruct(b, cur)
		}
		cset := boxSetOf(cur.boxes, s.n)
		reach := s.flood(cur.pcanon, cset)
		for _, c := range reach {
			seen[c] = true
		}
		for _, i := range cur.boxes {
			r, c := i/s.cols, i%s.cols
			for _, d := range allDirs {
				dr, dc := d.delta()
				sr, sc := r-dr, c-dc // the player stands here
				tr, tc := r+dr, c+dc // the box moves here
				if sr < 0 || sr >= s.rows || sc < 0 || sc >= s.cols {
					continue
				}
				if tr < 0 || tr >= s.rows || tc < 0 || tc >= s.cols {
					continue
				}
				stand := sr*s.cols + sc
				to := tr*s.cols + tc
				if !seen[stand] || s.walls[to] || cset[to] || !s.good[to] {
					continue
				}
				// The new boxes: i out, to in, sorted.
				nboxes := make([]int, 0, len(cur.boxes))
				for _, x := range cur.boxes {
					if x != i {
						nboxes = append(nboxes, x)
					}
				}
				nboxes = append(nboxes, to)
				sort.Ints(nboxes)
				nset := boxSetOf(nboxes, s.n)
				if !s.goals[to] && s.frozen(to, nset, prog) {
					continue // a freeze deadlock
				}
				pcanon := s.canonical(i, nset)
				k := s.key(nboxes, pcanon)
				if old, ok := visited[k]; ok && old <= cur.g+1 {
					continue
				}
				visited[k] = cur.g + 1
				nd := &sqNode{boxes: nboxes, pcanon: pcanon, g: cur.g + 1, parent: cur, from: i, dir: d, stand: stand}
				nd.f = nd.g + s.heuristic(nboxes)
				heap.Push(pq, nd)
			}
		}
		for _, c := range reach {
			seen[c] = false
		}
	}
	return "", nil, false
}

// boxSetOf renders the box cells as a lookup slice.
func boxSetOf(boxes []int, n int) []bool {
	set := make([]bool, n)
	for _, i := range boxes {
		set[i] = true
	}
	return set
}

// allOnGoals reports whether every box stands on a goal.
func (s *solver) allOnGoals(boxes []int) bool {
	for _, i := range boxes {
		if !s.goals[i] {
			return false
		}
	}
	return true
}

// heuristic sums, per box, the fewest pushes to the nearest goal.
func (s *solver) heuristic(boxes []int) int {
	h := 0
	for _, i := range boxes {
		h += s.minDist[i]
	}
	return h
}

// flood returns the cells the player can reach from p with the given boxes.
func (s *solver) flood(p int, boxSet []bool) []int {
	seen := make([]bool, s.n)
	out := make([]int, 0, 16)
	seen[p] = true
	q := []int{p}
	for len(q) > 0 {
		c := q[len(q)-1]
		q = q[:len(q)-1]
		out = append(out, c)
		r, col := c/s.cols, c%s.cols
		for _, d := range allDirs {
			dr, dc := d.delta()
			rr, cc := r+dr, col+dc
			if rr < 0 || rr >= s.rows || cc < 0 || cc >= s.cols {
				continue
			}
			j := rr*s.cols + cc
			if !seen[j] && !s.walls[j] && !boxSet[j] {
				seen[j] = true
				q = append(q, j)
			}
		}
	}
	return out
}

// canonical returns the smallest cell of the region the player reaches from
// p; two states with the same boxes and the same canonical cell have the
// same reachable region, so they are the same state.
func (s *solver) canonical(p int, boxSet []bool) int {
	reach := s.flood(p, boxSet)
	min := reach[0]
	for _, c := range reach {
		if c < min {
			min = c
		}
	}
	return min
}

// key encodes a state (sorted boxes plus canonical player cell) as a string.
func (s *solver) key(boxes []int, p int) string {
	var buf []byte
	for _, b := range boxes {
		buf = binary.AppendUvarint(buf, uint64(b))
	}
	buf = binary.AppendUvarint(buf, uint64(p))
	return string(buf)
}

// reconstruct walks the push chain back to the root, adding the walking
// moves between the pushes, and returns the solution line and its pushes.
func (s *solver) reconstruct(b *Board, leaf *sqNode) (string, []PushInfo, bool) {
	var chain []*sqNode
	for nd := leaf; nd != nil; nd = nd.parent {
		if nd.from >= 0 {
			chain = append(chain, nd)
		}
	}
	// chain is leaf-first; reverse it.
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	boxSet := make([]bool, s.n)
	for i := 0; i < s.n; i++ {
		if b.boxes[i] {
			boxSet[i] = true
		}
	}
	player := b.player
	var sb strings.Builder
	pushes := make([]PushInfo, 0, len(chain))
	for _, nd := range chain {
		path := s.walkPath(player, nd.stand, boxSet)
		if path == "" && player != nd.stand {
			return "", nil, false // cannot happen: the search reached it
		}
		sb.WriteString(path)
		sb.WriteByte(pushLetter(nd.dir))
		pushes = append(pushes, PushInfo{box: nd.from, dir: nd.dir})
		dr, dc := nd.dir.delta()
		boxSet[nd.from] = false
		boxSet[(nd.from/s.cols+dr)*s.cols+(nd.from%s.cols+dc)] = true
		player = nd.from
	}
	return sb.String(), pushes, true
}

// walkPath returns the lower-case letters walking the player from p to
// target around the boxes, or "" when they already stand there.
func (s *solver) walkPath(p, target int, boxSet []bool) string {
	if p == target {
		return ""
	}
	prev := make([]int, s.n)
	prevDir := make([]Dir, s.n)
	for i := range prev {
		prev[i] = -1
	}
	prev[p] = p
	q := []int{p}
	for len(q) > 0 {
		c := q[len(q)-1]
		q = q[:len(q)-1]
		if c == target {
			break
		}
		r, col := c/s.cols, c%s.cols
		for _, d := range allDirs {
			dr, dc := d.delta()
			rr, cc := r+dr, col+dc
			if rr < 0 || rr >= s.rows || cc < 0 || cc >= s.cols {
				continue
			}
			j := rr*s.cols + cc
			if prev[j] >= 0 || s.walls[j] || boxSet[j] {
				continue
			}
			prev[j] = c
			prevDir[j] = d
			q = append(q, j)
		}
	}
	if prev[target] < 0 || prev[target] == target {
		return ""
	}
	var rev []Dir
	for c := target; c != p; c = prev[c] {
		rev = append(rev, prevDir[c])
	}
	var sb strings.Builder
	for i := len(rev) - 1; i >= 0; i-- {
		sb.WriteByte(dirLetter(rev[i]))
	}
	return sb.String()
}

func dirLetter(d Dir) byte  { return []byte{'l', 'u', 'r', 'd'}[d] }
func pushLetter(d Dir) byte { return []byte{'L', 'U', 'R', 'D'}[d] }
