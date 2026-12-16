// Package solve finds solutions for Sokoban positions: a push-based A*
// search over box configurations with a dead-square prune and a minimum-cost
// box-to-goal matching heuristic. It is the program's own solver — no
// external solver programs or libraries. A solution is a string of the
// Sokoban Wiki letters l u r d, upper case where a box is pushed; walking
// moves between pushes are included, lower case.
package solve

import (
	"container/heap"
	"math"
	"sort"
	"strconv"
	"strings"

	"qwenban/internal/game"
)

// Push is one push of a solution: the square of the box before the push
// (0-based row and column, top left) and the direction it is pushed.
type Push struct {
	Row, Col int
	Dir      game.Dir
}

// Result is a solution found by SolveBoard.
type Result struct {
	Moves     string // l u r d letters, upper case where a box is pushed
	FirstPush *Push  // the solution's first push; nil when Moves is empty
}

// SolveBoard finds a solution for the position p. It reports ok=false when
// the position has no solution (the search is exhausted). Solutions are not
// required to be move-optimal; every push of a returned solution pushes a
// box onto a square from which a goal is still reachable.
func SolveBoard(p game.Pos) (Result, bool) {
	s := &solver{p: p}
	s.precompute()
	boxes := s.boxSquares()
	if len(boxes) > len(s.goals) {
		return Result{}, false // more boxes than goals: never solvable
	}
	if s.allOnGoals(boxes) {
		return Result{}, true // already solved: the empty solution
	}
	return s.search(boxes)
}

// solver holds the static board and the precomputed push distances.
type solver struct {
	p     game.Pos
	goals []int   // goal square indices
	dist  [][]int // dist[g][cell]: min pushes cell→goal g, -1 when unreachable
	alive []bool  // cell is not a dead square (some goal reachable from it)
	h, w  int
}

func (s *solver) precompute() {
	s.h, s.w = s.p.H, s.p.W
	s.alive = make([]bool, s.h*s.w)
	for i := range s.p.Goals {
		if s.p.Goals[i] {
			s.goals = append(s.goals, i)
		}
	}
	// Reverse BFS over the push graph from each goal: a box on square x can
	// be pushed to x+d when the player square x-d is free, so from a
	// reached square y the box could have come from x = y-d when y-2d (the
	// player square of that push) is free. Boxes are ignored: the distances
	// are lower bounds, which keeps the heuristic admissible.
	s.dist = make([][]int, len(s.goals))
	for gi, g := range s.goals {
		dist := make([]int, s.h*s.w)
		for i := range dist {
			dist[i] = -1
		}
		dist[g] = 0
		s.alive[g] = true // a box on a goal is alive by definition
		queue := []int{g}
		for len(queue) > 0 {
			y := queue[0]
			queue = queue[1:]
			yr, yc := y/s.w, y%s.w
			for _, d := range dirs {
				xr, xc := yr-d.dr, yc-d.dc
				pr, pc := yr-2*d.dr, yc-2*d.dc
				if xr < 0 || xr >= s.h || xc < 0 || xc >= s.w {
					continue
				}
				x := xr*s.w + xc
				if s.p.Walls[x] || dist[x] >= 0 {
					continue
				}
				if pr < 0 || pr >= s.h || pc < 0 || pc >= s.w || s.p.Walls[pr*s.w+pc] {
					continue
				}
				dist[x] = dist[y] + 1
				s.alive[x] = true
				queue = append(queue, x)
			}
		}
		s.dist[gi] = dist
	}
}

type dir struct {
	g  game.Dir
	dr int
	dc int
}

var dirs = []dir{
	{game.Up, -1, 0},
	{game.Down, 1, 0},
	{game.Left, 0, -1},
	{game.Right, 0, 1},
}

func (s *solver) boxSquares() []int {
	var out []int
	for i := range s.p.Boxes {
		if s.p.Boxes[i] {
			out = append(out, i)
		}
	}
	sort.Ints(out)
	return out
}

func (s *solver) allOnGoals(boxes []int) bool {
	for _, b := range boxes {
		if !s.p.Goals[b] {
			return false
		}
	}
	return true
}

const big = 1 << 20 // stands in for "unreachable" in the cost matrix

// matching returns the minimum total push distance of an assignment of the
// boxes to distinct goals, or big when no finite assignment exists. It is a
// lower bound on the pushes left: admissible for A*.
func (s *solver) matching(boxes []int) int {
	n, m := len(boxes), len(s.goals)
	if n > m {
		return big
	}
	// 1-based cost matrix for hungarian: a[i][j], box i, goal j.
	a := make([][]int, n+1)
	for i := 1; i <= n; i++ {
		a[i] = make([]int, m+1)
		for j := 1; j <= m; j++ {
			d := s.dist[j-1][boxes[i-1]]
			if d < 0 {
				a[i][j] = big
			} else {
				a[i][j] = d
			}
		}
	}
	cost := hungarian(a, n, m)
	if cost >= big {
		return big
	}
	return cost
}

// hungarian solves the rectangular assignment problem (n rows <= m columns,
// 1-based matrix a) with the classic O(n^2 m) potential algorithm and
// returns the minimum total cost.
func hungarian(a [][]int, n, m int) int {
	const inf = math.MaxInt32
	u := make([]int, n+1)
	v := make([]int, m+1)
	p := make([]int, m+1) // p[j] = row assigned to column j, 0 when none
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
				cur := a[i0][j] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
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
	cost := 0
	for j := 1; j <= m; j++ {
		if p[j] != 0 {
			cost += a[p[j]][j]
		}
	}
	return cost
}

// node is one A* state: the sorted box squares, the player square, and the
// link to the state it came from with the walk and the push that led here.
type node struct {
	key     string
	g, h    int
	boxes   []int
	player  int
	parent  *node
	walk    string // walking letters from the parent player square to the pushing square
	pushBox int    // pushed box square before the push
	pushDir game.Dir
}

func (n *node) f() int { return n.g + n.h }

type nodeHeap []*node

func (h nodeHeap) Len() int { return len(h) }
func (h nodeHeap) Less(i, j int) bool {
	if h[i].f() != h[j].f() {
		return h[i].f() < h[j].f()
	}
	if h[i].g != h[j].g {
		return h[i].g > h[j].g // deeper states first among equal f
	}
	return h[i].h < h[j].h
}
func (h nodeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)   { *h = append(*h, x.(*node)) }
func (h *nodeHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func (s *solver) search(boxes []int) (Result, bool) {
	start := &node{boxes: boxes, player: s.p.PR*s.w + s.p.PC}
	start.key = s.key(s.canonical(start.boxes, start.player), start.boxes)
	h0 := s.matching(start.boxes)
	if h0 >= big {
		return Result{}, false
	}
	start.h = h0
	open := nodeHeap{start}
	best := map[string]int{start.key: 0}

	for open.Len() > 0 {
		cur := heap.Pop(&open).(*node)
		if bg, ok := best[cur.key]; ok && bg < cur.g {
			continue // stale entry
		}
		if s.allOnGoals(cur.boxes) {
			return s.reconstruct(cur), true
		}
		boxAt := make([]bool, s.h*s.w)
		for _, b := range cur.boxes {
			boxAt[b] = true
		}
		// Walking region of the player: visited and parent per square.
		region := s.walkRegion(cur.player, boxAt)
		for _, b := range cur.boxes {
			br, bc := b/s.w, b%s.w
			for _, d := range dirs {
				sr, sc := br-d.dr, bc-d.dc
				tr, tc := br+d.dr, bc+d.dc
				if sr < 0 || sr >= s.h || sc < 0 || sc >= s.w || tr < 0 || tr >= s.h || tc < 0 || tc >= s.w {
					continue
				}
				stand, dest := sr*s.w+sc, tr*s.w+tc
				if s.p.Walls[stand] || s.p.Walls[dest] || boxAt[dest] || !s.alive[dest] {
					continue
				}
				if !region[stand] { // the player cannot get behind the box
					continue
				}
				newBoxes := make([]int, 0, len(cur.boxes))
				for _, x := range cur.boxes {
					if x == b {
						newBoxes = append(newBoxes, dest)
					} else {
						newBoxes = append(newBoxes, x)
					}
				}
				sort.Ints(newBoxes)
				newPlayer := b
				key := s.key(s.canonical(newBoxes, newPlayer), newBoxes)
				g2 := cur.g + 1
				h2 := s.matching(newBoxes)
				if h2 >= big {
					continue // a box is beyond every goal now
				}
				if bg, ok := best[key]; ok && bg <= g2 {
					continue
				}
				best[key] = g2
				n := &node{
					key: key, g: g2, h: h2,
					boxes: newBoxes, player: newPlayer,
					parent:  cur,
					walk:    s.walkPath(cur.player, stand, boxAt),
					pushBox: b, pushDir: d.g,
				}
				heap.Push(&open, n)
			}
		}
	}
	return Result{}, false
}

// walkRegion returns the squares the player reaches from `from` without
// crossing boxes or walls.
func (s *solver) walkRegion(from int, boxAt []bool) []bool {
	region := make([]bool, s.h*s.w)
	region[from] = true
	queue := []int{from}
	for len(queue) > 0 {
		y := queue[0]
		queue = queue[1:]
		yr, yc := y/s.w, y%s.w
		for _, d := range dirs {
			r, c := yr+d.dr, yc+d.dc
			if r < 0 || r >= s.h || c < 0 || c >= s.w {
				continue
			}
			i := r*s.w + c
			if region[i] || s.p.Walls[i] || boxAt[i] {
				continue
			}
			region[i] = true
			queue = append(queue, i)
		}
	}
	return region
}

// walkPath returns the walking letters from `from` to `to` (both square
// indices, in the same box-free region).
func (s *solver) walkPath(from, to int, boxAt []bool) string {
	if from == to {
		return ""
	}
	// BFS keeping parents, then trace the path back.
	parent := make([]int, s.h*s.w)
	for i := range parent {
		parent[i] = -1
	}
	parent[from] = from
	queue := []int{from}
	for len(queue) > 0 {
		y := queue[0]
		queue = queue[1:]
		if y == to {
			break
		}
		yr, yc := y/s.w, y%s.w
		for _, d := range dirs {
			r, c := yr+d.dr, yc+d.dc
			if r < 0 || r >= s.h || c < 0 || c >= s.w {
				continue
			}
			i := r*s.w + c
			if parent[i] >= 0 || s.p.Walls[i] || boxAt[i] {
				continue
			}
			parent[i] = y
			queue = append(queue, i)
		}
	}
	if parent[to] < 0 { // unreachable: cannot happen, callers check the region
		return ""
	}
	var rev []int
	for at := to; ; at = parent[at] {
		rev = append(rev, at)
		if at == from {
			break
		}
	}
	// rev runs [to, ..., from]; consecutive elements are one step apart.
	var out strings.Builder
	for j := len(rev) - 1; j > 0; j-- {
		cur, prev := rev[j], rev[j-1]
		switch {
		case prev == cur-s.w:
			out.WriteString("u")
		case prev == cur+s.w:
			out.WriteString("d")
		case prev == cur-1:
			out.WriteString("l")
		default:
			out.WriteString("r")
		}
	}
	return out.String()
}

// canonical returns the smallest square of the region the player reaches
// from `player` among the new box set: states that differ only in the
// player's square are the same state for the solver.
func (s *solver) canonical(boxes []int, player int) int {
	boxAt := make([]bool, s.h*s.w)
	for _, b := range boxes {
		boxAt[b] = true
	}
	region := s.walkRegion(player, boxAt)
	min := -1
	for i := range region {
		if region[i] && (min < 0 || i < min) {
			min = i
		}
	}
	return min
}

func (s *solver) key(canonical int, boxes []int) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(canonical))
	for _, x := range boxes {
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(x))
	}
	return b.String()
}

// reconstruct builds the move string and the first push from the goal node.
func (s *solver) reconstruct(goal *node) Result {
	var res Result
	var walks []string
	var pushes []Push
	for cur := goal; cur.parent != nil; cur = cur.parent {
		walks = append(walks, cur.walk+strings.ToUpper(cur.pushDir.String()))
		pushes = append(pushes, Push{Row: cur.pushBox / s.w, Col: cur.pushBox % s.w, Dir: cur.pushDir})
	}
	for i := len(walks) - 1; i >= 0; i-- {
		res.Moves += walks[i]
	}
	// Walking up from the goal, the last push collected is the first push
	// in time.
	res.FirstPush = &pushes[len(pushes)-1]
	return res
}
