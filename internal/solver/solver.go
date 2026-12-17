// Package solver finds Sokoban solutions with the program's own search:
// A* over box pushes, squares where a box can never reach a goal
// pruned, and a min-cost box-to-goal matching as the heuristic. No
// external solver, standard library only.
package solver

import (
	"container/heap"
	"errors"
	"math"
	"sort"
	"strings"

	"qwenban/internal/game"
)

// ErrNoSolution is returned by Solve when the position cannot be
// solved: the search has exhausted every reachable position.
var ErrNoSolution = errors.New("no solution")

// Push is one push of a solution: the square the box stands on before
// the push (index r*W+c, as in game.Board) and the direction it is
// pushed in.
type Push struct {
	Box int
	Dir game.Dir
}

// Solve finds a solution for the board's current position: the pushes
// and the full move string (l u r d, upper case where a box is pushed).
// An already-solved position gives an empty solution. ErrNoSolution
// when no solution exists.
func Solve(b game.Board) ([]Push, string, error) {
	n := b.W * b.H
	var boxes, goals []int
	for i := 0; i < n; i++ {
		if b.Boxes[i] {
			boxes = append(boxes, i)
		}
		if b.Goals[i] {
			goals = append(goals, i)
		}
	}
	sort.Ints(boxes)
	if len(boxes) == 0 {
		return nil, "", nil // nothing to push
	}
	solved := true
	for _, bi := range boxes {
		if !b.Goals[bi] {
			solved = false
			break
		}
	}
	if solved {
		return nil, "", nil
	}
	s := newSearch(b, goals)
	pushes, ok := s.run()
	if !ok {
		return nil, "", ErrNoSolution
	}
	return pushes, movesString(b, pushes), nil
}

// dirList is the four directions in a fixed order.
var dirList = [4]game.Dir{game.Up, game.Down, game.Left, game.Right}

// search is one A* run over the positions of one board.
type search struct {
	b      game.Board
	goals  []int
	dead   []bool  // dead[i]: a box on square i can never reach a goal
	dist   [][]int // dist[g][i]: pushes to bring a box from i to goal g (ignoring other boxes)
	closed map[string]int
	seen   []int // generation stamps for the reachability flood
	gen    int
}

func newSearch(b game.Board, goals []int) *search {
	s := &search{b: b, goals: goals, closed: map[string]int{}, seen: make([]int, b.W*b.H)}
	s.dead = s.deadSquares(goals)
	s.dist = s.goalDistances(goals)
	return s
}

// delta returns the row/column step of a direction.
func delta(d game.Dir) (int, int) { return d.Delta() }

// pushGraph walks the box-movement graph ignoring other boxes: a box
// on square p can be pushed to p+d when p+d and the square the player
// must stand on, p-d, are both free of walls. deadSquares and
// goalDistances both flood this graph backwards from the goals.
func (s *search) pushGraph() [][]int {
	n := s.b.W * s.b.H
	g := make([][]int, n)
	for i := 0; i < n; i++ {
		g[i] = make([]int, 0, 4)
	}
	for r := 0; r < s.b.H; r++ {
		for c := 0; c < s.b.W; c++ {
			p := r*s.b.W + c
			if s.b.Walls[p] {
				continue
			}
			for _, d := range dirList {
				dr, dc := delta(d)
				tr, tc := r+dr, c+dc
				pr, pc := r-dr, c-dc
				if tr < 0 || tr >= s.b.H || tc < 0 || tc >= s.b.W {
					continue
				}
				if pr < 0 || pr >= s.b.H || pc < 0 || pc >= s.b.W {
					continue
				}
				t, prc := tr*s.b.W+tc, pr*s.b.W+pc
				if s.b.Walls[t] || s.b.Walls[prc] {
					continue
				}
				g[p] = append(g[p], t)
			}
		}
	}
	return g
}

// reverse returns the reverse of an adjacency list.
func reverse(g [][]int) [][]int {
	n := len(g)
	r := make([][]int, n)
	for i := 0; i < n; i++ {
		for _, j := range g[i] {
			r[j] = append(r[j], i)
		}
	}
	return r
}

// deadSquares marks the squares where a box can never stand on the way
// to a goal: everything the goals cannot reach in the reverse push
// graph. A box pushed there is lost, so positions with one are never
// searched (pruning them cannot lose a solution).
func (s *search) deadSquares(goals []int) []bool {
	rev := reverse(s.pushGraph())
	dead := make([]bool, s.b.W*s.b.H)
	for i := range dead {
		dead[i] = true
	}
	queue := append([]int(nil), goals...)
	for _, g := range goals {
		dead[g] = false
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, q := range rev[p] {
			if dead[q] {
				dead[q] = false
				queue = append(queue, q)
			}
		}
	}
	return dead
}

// goalDistances returns dist[g][p]: the number of pushes to bring a
// box from square p to goal g, ignoring other boxes (math.MaxInt32
// when no such sequence exists).
func (s *search) goalDistances(goals []int) [][]int {
	rev := reverse(s.pushGraph())
	dist := make([][]int, len(goals))
	for gi, goal := range goals {
		d := make([]int, s.b.W*s.b.H)
		for i := range d {
			d[i] = math.MaxInt32
		}
		d[goal] = 0
		queue := []int{goal}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, q := range rev[p] {
				if d[q] == math.MaxInt32 {
					d[q] = d[p] + 1
					queue = append(queue, q)
				}
			}
		}
		dist[gi] = d
	}
	return dist
}

// node is one position in the search.
type node struct {
	boxes  []int // sorted box squares
	player int   // canonical: the lowest square the player can reach
	g      int   // pushes made
	f      int   // g + heuristic
	parent *node
	push   Push // the push that led here
}

// reach floods the squares the player can walk to from player, past
// the boxes (membership: s.seen[i] == s.gen). It returns the lowest
// reached square, the position's canonical player square.
func (s *search) reach(boxes []int, player int) int {
	s.gen++
	minIdx := player
	queue := []int{player}
	s.seen[player] = s.gen
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		r, c := p/s.b.W, p%s.b.W
		for _, d := range dirList {
			dr, dc := delta(d)
			tr, tc := r+dr, c+dc
			if tr < 0 || tr >= s.b.H || tc < 0 || tc >= s.b.W {
				continue
			}
			t := tr*s.b.W + tc
			if s.b.Walls[t] || s.seen[t] == s.gen || has(boxes, t) {
				continue
			}
			s.seen[t] = s.gen
			if t < minIdx {
				minIdx = t
			}
			queue = append(queue, t)
		}
	}
	return minIdx
}

// has reports whether the sorted slice holds x.
func has(xs []int, x int) bool {
	i := sort.SearchInts(xs, x)
	return i < len(xs) && xs[i] == x
}

// key encodes a position for the closed set.
func key(boxes []int, player int) string {
	b := make([]byte, 0, 2*(len(boxes)+1))
	for _, x := range boxes {
		b = append(b, byte(x), byte(x>>8))
	}
	b = append(b, byte(player), byte(player>>8))
	return string(b)
}

// heuristic is the min-cost matching of the boxes to the goals over the
// box-ignorant push distances: a lower bound on the pushes left.
func (s *search) heuristic(boxes []int) int {
	n := len(boxes)
	cost := make([][]int, n)
	for i, bi := range boxes {
		row := make([]int, len(s.goals))
		for g := range s.goals {
			row[g] = s.dist[g][bi]
			if row[g] >= math.MaxInt32 {
				row[g] = 1 << 20 // unreachable: heavy but finite
			}
		}
		cost[i] = row
	}
	return hungarian(cost)
}

// hungarian solves the min-cost assignment of rows to columns (the
// O(n^3) algorithm, e-maxx's version, 1-based internals).
func hungarian(cost [][]int) int {
	n := len(cost)
	if n == 0 {
		return 0
	}
	m := len(cost[0])
	u := make([]int, n+1)
	v := make([]int, m+1)
	p := make([]int, m+1) // p[j]: row assigned to column j (1-based, 0 = none)
	way := make([]int, m+1)
	const big = 1 << 20
	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]int, m+1)
		used := make([]bool, m+1)
		for k := 1; k <= m; k++ {
			minv[k] = big * 4
		}
		for {
			used[j0] = true
			i0 := p[j0]
			delt := big * 4
			j1 := -1
			for j := 1; j <= m; j++ {
				if used[j] {
					continue
				}
				cur := cost[i0-1][j-1] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delt {
					delt = minv[j]
					j1 = j
				}
			}
			for j := 0; j <= m; j++ {
				if used[j] {
					u[p[j]] += delt
					v[j] -= delt
				} else {
					minv[j] -= delt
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
	return total
}

// nodeHeap is the A* open set, ordered by f.
type nodeHeap []*node

func (h nodeHeap) Len() int            { return len(h) }
func (h nodeHeap) Less(i, j int) bool  { return h[i].f < h[j].f }
func (h nodeHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x interface{}) { *h = append(*h, x.(*node)) }
func (h *nodeHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// run searches for a solution and returns its pushes.
func (s *search) run() ([]Push, bool) {
	start := s.startBoxes()
	root := &node{boxes: start, g: 0}
	root.player = s.reach(start, s.b.Player)
	root.f = s.heuristic(start)
	open := &nodeHeap{root}
	s.closed[key(root.boxes, root.player)] = 0
	for open.Len() > 0 {
		cur := heap.Pop(open).(*node)
		if allOnGoals(s, cur.boxes) {
			var pushes []Push
			for n := cur; n.parent != nil; n = n.parent {
				pushes = append(pushes, n.push)
			}
			// reverse into push order
			for i, j := 0, len(pushes)-1; i < j; i, j = i+1, j-1 {
				pushes[i], pushes[j] = pushes[j], pushes[i]
			}
			return pushes, true
		}
		// flood the player's reachable squares once per position; the
		// successor loop below re-floods for each push's canonical
		// player, so this flood is snapshotted first
		s.reach(cur.boxes, cur.player)
		reachNow := make([]bool, len(s.b.Walls))
		for i := range reachNow {
			reachNow[i] = s.seen[i] == s.gen
		}
		for _, bi := range cur.boxes {
			br, bc := bi/s.b.W, bi%s.b.W
			for _, d := range dirList {
				dr, dc := delta(d)
				tr, tc := br+dr, bc+dc
				if tr < 0 || tr >= s.b.H || tc < 0 || tc >= s.b.W {
					continue
				}
				target := tr*s.b.W + tc
				if s.b.Walls[target] || has(cur.boxes, target) || s.dead[target] {
					continue
				}
				pr, pc := br-dr, bc-dc
				if pr < 0 || pr >= s.b.H || pc < 0 || pc >= s.b.W {
					continue
				}
				behind := pr*s.b.W + pc
				if !reachNow[behind] {
					continue
				}
				next := make([]int, 0, len(cur.boxes))
				for _, x := range cur.boxes {
					if x == bi {
						next = append(next, target)
					} else {
						next = append(next, x)
					}
				}
				sort.Ints(next)
				np := s.reach(next, bi)
				k := key(next, np)
				g2 := cur.g + 1
				if old, ok := s.closed[k]; ok && old <= g2 {
					continue
				}
				s.closed[k] = g2
				nn := &node{boxes: next, player: np, g: g2, parent: cur,
					push: Push{Box: bi, Dir: d}}
				nn.f = g2 + s.heuristic(next)
				heap.Push(open, nn)
			}
		}
	}
	return nil, false
}

// startBoxes returns the sorted box squares of the starting position.
func (s *search) startBoxes() []int {
	var boxes []int
	for i := 0; i < len(s.b.Boxes); i++ {
		if s.b.Boxes[i] {
			boxes = append(boxes, i)
		}
	}
	sort.Ints(boxes)
	return boxes
}

// allOnGoals reports whether every box stands on a goal.
func allOnGoals(s *search, boxes []int) bool {
	for _, bi := range boxes {
		if !s.b.Goals[bi] {
			return false
		}
	}
	return true
}

// movesString turns the pushes of a solution into the full move
// string: for each push, the walk to the square behind the box (lower
// case) and the push itself (upper case).
func movesString(b game.Board, pushes []Push) string {
	boxes := make([]bool, len(b.Boxes))
	copy(boxes, b.Boxes)
	player := b.Player
	var out strings.Builder
	for _, p := range pushes {
		dr, dc := delta(p.Dir)
		br, bc := p.Box/b.W, p.Box%b.W
		behind := (br-dr)*b.W + (bc - dc)
		for _, d := range path(b, boxes, player, behind) {
			out.WriteString(strings.ToLower(dirLetter(d)))
		}
		out.WriteString(strings.ToUpper(dirLetter(p.Dir)))
		boxes[p.Box] = false
		boxes[(br+dr)*b.W+(bc+dc)] = true
		player = p.Box
	}
	return out.String()
}

// dirLetter maps a direction to its Sokoban letter.
func dirLetter(d game.Dir) string {
	switch d {
	case game.Up:
		return "u"
	case game.Down:
		return "d"
	case game.Left:
		return "l"
	case game.Right:
		return "r"
	}
	return "?"
}

// path returns the directions the player walks from start to goal,
// past the boxes, or nil when unreachable (cannot happen inside a
// solution).
func path(b game.Board, boxes []bool, start, goal int) []game.Dir {
	if start == goal {
		return nil
	}
	parent := make([]int, len(boxes))
	dir := make([]game.Dir, len(boxes))
	seen := make([]bool, len(boxes))
	seen[start] = true
	queue := []int{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		r, c := p/b.W, p%b.W
		for _, d := range dirList {
			dr, dc := delta(d)
			tr, tc := r+dr, c+dc
			if tr < 0 || tr >= b.H || tc < 0 || tc >= b.W {
				continue
			}
			t := tr*b.W + tc
			if seen[t] || b.Walls[t] || boxes[t] {
				continue
			}
			seen[t] = true
			parent[t] = p
			dir[t] = d
			if t == goal {
				var dirs []game.Dir
				for x := t; x != start; x = parent[x] {
					dirs = append(dirs, dir[x])
				}
				for i, j := 0, len(dirs)-1; i < j; i, j = i+1, j-1 {
					dirs[i], dirs[j] = dirs[j], dirs[i]
				}
				return dirs
			}
			queue = append(queue, t)
		}
	}
	return nil
}
