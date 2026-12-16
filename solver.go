package main

import (
	"container/heap"
	"sort"
)

// dirs are the four push directions, in a fixed order so the search is
// deterministic.
var dirs = [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} // up, down, left, right

// push is one push of a solution: the box at (bx, by) moves one square in
// (dx, dy).
type push struct {
	bx, by, dx, dy int
}

// dirName names a push direction the way the hint line does.
func dirName(dx, dy int) string {
	switch {
	case dx == 1:
		return "right"
	case dx == -1:
		return "left"
	case dy == -1:
		return "up"
	default:
		return "down"
	}
}

// moveLetter maps a direction to the Sokoban solution letter (lower case;
// a push is written upper case by the caller).
func moveLetter(dx, dy int) byte {
	switch {
	case dx == 1:
		return 'r'
	case dx == -1:
		return 'l'
	case dy == -1:
		return 'u'
	default:
		return 'd'
	}
}

// solver holds the static facts of one board and searches over it.
type solver struct {
	b        Board
	w, h     int
	n        int // w*h
	wall     []bool
	goals    []int
	dead     []bool  // squares a box on can never reach a goal
	goalDist [][]int // goalDist[j][i]: BFS distance from goal j to square i, ignoring boxes
}

// Solve finds a solution for b: one line of the letters l u r d, upper
// case where a box is pushed (the case carries no meaning for the game).
// It returns the solution and its first push (what a hint names); ok is
// false when the position cannot be solved. The search is A* over pushes:
// a state is the sorted box squares plus the player's reachable region
// (normalised to its smallest square); dead squares and frozen boxes are
// pruned; the heuristic is the cheapest box-to-goal assignment, a lower
// bound on the pushes left. Ties break by deeper g, then by state key, so
// the same board always yields the same solution.
func Solve(b Board) (sol string, first *push, ok bool) {
	s := newSolver(b)
	if s.isSolved(b.boxes) {
		return "", nil, true // solved before the first move
	}
	nodes := map[string]*snode{}
	best := map[string]int{} // state key -> best g seen
	var open snodeHeap

	root := &snode{boxes: append([][2]int(nil), b.boxes...)}
	s.sortBoxes(root.boxes)
	root.player = s.canonical(b.px, b.py, root.boxes)
	root.key = s.stateKey(root.boxes, root.player)
	root.h = s.heuristic(root.boxes)
	nodes[root.key] = root
	heap.Push(&open, root)

	var goal *snode
	for len(open) > 0 {
		cur := heap.Pop(&open).(*snode)
		if best[cur.key] < cur.g {
			continue // a cheaper path to this state was already expanded
		}
		if s.isSolved(cur.boxes) {
			goal = cur
			break
		}
		for _, next := range s.expand(cur) {
			if old, seen := best[next.key]; seen && old <= next.g {
				continue
			}
			best[next.key] = next.g
			if _, seen := nodes[next.key]; !seen {
				nodes[next.key] = next
				heap.Push(&open, next)
			}
		}
	}
	if goal == nil {
		return "", nil, false
	}

	// Walk the goal state back to the root: every edge is a walk that
	// sets the player up plus the push, upper case.
	var chain []*snode
	for n := goal; n != nil; {
		chain = append(chain, n)
		p, ok := nodes[n.parent]
		if !ok {
			break // the root: its parent is ""
		}
		n = p
	}
	if len(chain) < 2 {
		return "", nil, true // unreachable: solved at the start
	}
	var sb []byte
	// The real player position at the start of the first edge: the board's
	// own. After a push it is the pushed box's old square.
	px, py := b.px, b.py
	for k := len(chain) - 1; k > 0; k-- {
		// chain runs goal-first, root-last: the edge root-ward of
		// chain[k] is chain[k-1].
		child, parent := chain[k-1], chain[k]
		for _, step := range s.walkTo(parent, child, px, py) {
			sb = append(sb, moveLetter(step[0], step[1]))
		}
		sb = append(sb, upper(moveLetter(child.push.dx, child.push.dy)))
		px, py = child.push.bx, child.push.by
	}
	fp := chain[len(chain)-2].push
	return string(sb), &fp, true
}

func upper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	return c
}

func (s *solver) isSolved(boxes [][2]int) bool {
	for _, p := range boxes {
		if !s.b.isGoal(p[0], p[1]) {
			return false
		}
	}
	return true
}

// newSolver precomputes walls, goals, dead squares and goal distances.
func newSolver(b Board) *solver {
	s := &solver{b: b, w: b.w, h: b.h, n: b.w * b.h}
	s.wall = make([]bool, s.n)
	s.dead = make([]bool, s.n)
	for i := 0; i < s.n; i++ {
		s.wall[i] = b.grid[i] == '#'
		if b.goals[i] {
			s.goals = append(s.goals, i)
		}
	}
	s.computeDead()
	s.computeGoalDist()
	return s
}

// computeDead marks the squares a box on can never reach a goal: a square
// is alive when some push could take it to an alive square with the player
// able to stand behind the box — a fixpoint from the goals, other boxes
// aside (the standard static deadlock set: corners, wall lines without a
// goal, dead ends, ...).
func (s *solver) computeDead() {
	alive := make([]bool, s.n)
	for _, g := range s.goals {
		alive[g] = true
	}
	for {
		changed := false
		for y := 0; y < s.h; y++ {
			for x := 0; x < s.w; x++ {
				i := y*s.w + x
				if alive[i] || s.wall[i] {
					continue
				}
				for _, d := range dirs {
					tx, ty := x+d[0], y+d[1] // the box lands here
					px, py := x-d[0], y-d[1] // the player stands here
					if tx < 0 || ty < 0 || tx >= s.w || ty >= s.h {
						continue
					}
					if px < 0 || py < 0 || px >= s.w || py >= s.h {
						continue
					}
					if s.wall[ty*s.w+tx] || s.wall[py*s.w+px] {
						continue
					}
					if alive[ty*s.w+tx] {
						alive[i] = true
						changed = true
						break
					}
				}
			}
		}
		if !changed {
			break
		}
	}
	for i := 0; i < s.n; i++ {
		s.dead[i] = !s.wall[i] && !alive[i]
	}
}

// computeGoalDist fills goalDist[j] with the BFS distance from goal j to
// every square, ignoring boxes (-1 when unreachable).
func (s *solver) computeGoalDist() {
	s.goalDist = make([][]int, len(s.goals))
	for j, g := range s.goals {
		dist := make([]int, s.n)
		for i := range dist {
			dist[i] = -1
		}
		dist[g] = 0
		queue := []int{g}
		for len(queue) > 0 {
			i := queue[0]
			queue = queue[1:]
			x, y := i%s.w, i/s.w
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= s.w || ny >= s.h {
					continue
				}
				k := ny*s.w + nx
				if s.wall[k] || dist[k] >= 0 {
					continue
				}
				dist[k] = dist[i] + 1
				queue = append(queue, k)
			}
		}
		s.goalDist[j] = dist
	}
}

// snode is one search state: the sorted box squares, the player's
// canonical square, the cost g, the heuristic h and the edge that led here.
type snode struct {
	key    string
	boxes  [][2]int
	player int
	g, h   int
	parent string
	push   push
}

// snodeHeap orders by f, then deeper g, then the key for determinism.
type snodeHeap []*snode

func (hd snodeHeap) Len() int { return len(hd) }
func (hd snodeHeap) Less(i, j int) bool {
	a, b := hd[i], hd[j]
	if a.g+a.h != b.g+b.h {
		return a.g+a.h < b.g+b.h
	}
	if a.g != b.g {
		return a.g > b.g
	}
	return a.key < b.key
}
func (hd snodeHeap) Swap(i, j int)       { hd[i], hd[j] = hd[j], hd[i] }
func (hd *snodeHeap) Push(x interface{}) { *hd = append(*hd, x.(*snode)) }
func (hd *snodeHeap) Pop() interface{} {
	old := *hd
	n := len(old)
	x := old[n-1]
	*hd = old[:n-1]
	return x
}

// sortBoxes orders boxes by square, so equal states share one key.
func (s *solver) sortBoxes(boxes [][2]int) {
	sort.Slice(boxes, func(i, j int) bool {
		return boxes[i][1]*s.w+boxes[i][0] < boxes[j][1]*s.w+boxes[j][0]
	})
}

// stateKey encodes a state: the sorted box squares, then the canonical
// player square, two bytes each (boards here stay far below 65536 squares).
func (s *solver) stateKey(boxes [][2]int, player int) string {
	idx := make([]int, len(boxes))
	for i, p := range boxes {
		idx[i] = p[1]*s.w + p[0]
	}
	sort.Ints(idx)
	buf := make([]byte, 0, 2*(len(idx)+1))
	for _, i := range idx {
		buf = append(buf, byte(i), byte(i>>8))
	}
	buf = append(buf, byte(player), byte(player>>8))
	return string(buf)
}

// reachable returns the squares the player can reach from (x, y) with the
// given boxes in the way.
func (s *solver) reachable(x, y int, boxes [][2]int) map[int]bool {
	occ := make(map[int]bool, len(boxes))
	for _, p := range boxes {
		occ[p[1]*s.w+p[0]] = true
	}
	seen := map[int]bool{y*s.w + x: true}
	stack := []int{y*s.w + x}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		cx, cy := i%s.w, i/s.w
		for _, d := range dirs {
			nx, ny := cx+d[0], cy+d[1]
			if nx < 0 || ny < 0 || nx >= s.w || ny >= s.h {
				continue
			}
			j := ny*s.w + nx
			if seen[j] || s.wall[j] || occ[j] {
				continue
			}
			seen[j] = true
			stack = append(stack, j)
		}
	}
	return seen
}

// canonical returns the smallest square of the player's reachable region:
// the state's player proxy.
func (s *solver) canonical(x, y int, boxes [][2]int) int {
	seen := s.reachable(x, y, boxes)
	min := -1
	for i := range seen {
		if min < 0 || i < min {
			min = i
		}
	}
	return min
}

// expand returns the states one push away from cur.
func (s *solver) expand(cur *snode) []*snode {
	occ := make(map[int]bool, len(cur.boxes))
	for _, p := range cur.boxes {
		occ[p[1]*s.w+p[0]] = true
	}
	px, py := cur.player%s.w, cur.player/s.w
	reg := s.reachable(px, py, cur.boxes)
	var out []*snode
	for bi, bp := range cur.boxes {
		for _, d := range dirs {
			tx, ty := bp[0]+d[0], bp[1]+d[1] // the box lands here
			sx, sy := bp[0]-d[0], bp[1]-d[1] // the player stands here
			if tx < 0 || ty < 0 || tx >= s.w || ty >= s.h {
				continue
			}
			if sx < 0 || sy < 0 || sx >= s.w || sy >= s.h {
				continue
			}
			to, from := ty*s.w+tx, sy*s.w+sx
			if s.wall[to] || occ[to] || s.dead[to] {
				continue // wall, another box, or a dead square
			}
			if !reg[from] {
				continue // the player cannot get behind the box
			}
			boxes := append([][2]int(nil), cur.boxes...)
			boxes[bi] = [2]int{tx, ty}
			newOcc := make(map[int]bool, len(boxes))
			for _, p := range boxes {
				newOcc[p[1]*s.w+p[0]] = true
			}
			if !s.b.isGoal(tx, ty) && s.isFrozen(to, newOcc) {
				continue // a frozen box off a goal: a deadlock
			}
			next := &snode{
				boxes: boxes,
				// The player ends on the box's old square after the
				// push; canonicalise that region.
				player: s.canonical(bp[0], bp[1], boxes),
				g:      cur.g + 1,
				parent: cur.key,
				push:   push{bx: bp[0], by: bp[1], dx: d[0], dy: d[1]},
			}
			s.sortBoxes(next.boxes)
			next.key = s.stateKey(next.boxes, next.player)
			next.h = s.heuristic(next.boxes)
			out = append(out, next)
		}
	}
	return out
}

// isFrozen reports whether the box at square i can never move again:
// blocked on both axes by walls and by boxes that are themselves frozen
// (recursively; a cycle counts as frozen, results are memoised so a box
// judged movable is never re-judged).
func (s *solver) isFrozen(i int, occ map[int]bool) bool {
	return s.frozen(i, occ, map[int]bool{}, map[int]bool{})
}

func (s *solver) frozen(i int, occ, res, vis map[int]bool) bool {
	if v, ok := res[i]; ok {
		return v
	}
	if vis[i] {
		return true // a cycle: assume frozen (conservative)
	}
	vis[i] = true
	x, y := i%s.w, i/s.w
	hMov := true
	for _, dx := range []int{-1, 1} {
		nx, ny := x+dx, y
		if nx < 0 || nx >= s.w || s.wall[ny*s.w+nx] {
			hMov = false
			break
		}
		j := ny*s.w + nx
		if occ[j] && s.frozen(j, occ, res, vis) {
			hMov = false
			break
		}
	}
	vMov := true
	for _, dy := range []int{-1, 1} {
		nx, ny := x, y+dy
		if ny < 0 || ny >= s.h || s.wall[ny*s.w+nx] {
			vMov = false
			break
		}
		j := ny*s.w + nx
		if occ[j] && s.frozen(j, occ, res, vis) {
			vMov = false
			break
		}
	}
	res[i] = !hMov && !vMov
	return res[i]
}

// heuristic is a lower bound on the pushes left: every box must end on a
// distinct goal, so the cheapest box-to-goal assignment over the goal
// distances (boxes aside) bounds the rest. Unreachable boxes count 0 —
// such a position is unsolvable and the search proves it.
func (s *solver) heuristic(boxes [][2]int) int {
	if len(s.goals) == 0 || len(boxes) == 0 {
		return 0
	}
	d := make([][]int, len(boxes))
	for i, p := range boxes {
		row := make([]int, len(s.goals))
		for j := range s.goals {
			row[j] = s.goalDist[j][p[1]*s.w+p[0]]
			if row[j] < 0 {
				row[j] = 0
			}
		}
		d[i] = row
	}
	return s.assign(d)
}

// assign finds the cheapest box-to-goal assignment by branch and bound.
func (s *solver) assign(d [][]int) int {
	best := 1 << 30
	taken := make([]bool, len(s.goals))
	s.assignRec(d, 0, 0, &best, taken)
	return best
}

func (s *solver) assignRec(d [][]int, row, sum int, best *int, taken []bool) {
	if sum >= *best {
		return // the partial sum alone already loses
	}
	if row == len(d) {
		*best = sum
		return
	}
	for j := range d[row] {
		if taken[j] {
			continue
		}
		taken[j] = true
		s.assignRec(d, row+1, sum+d[row][j], best, taken)
		taken[j] = false
	}
}

// walkTo returns the steps that walk the player from (x, y) — where the
// previous push left them — to the square behind the push (over squares
// that are not walls and not the parent's boxes). The push itself is added
// by the caller, upper case.
func (s *solver) walkTo(parent, child *snode, x, y int) [][2]int {
	occ := make(map[int]bool, len(parent.boxes))
	for _, p := range parent.boxes {
		occ[p[1]*s.w+p[0]] = true
	}
	standX, standY := child.push.bx-child.push.dx, child.push.by-child.push.dy
	stand := standY*s.w + standX
	path := s.bfsPath(y*s.w+x, stand, occ)
	if path == nil {
		return nil // cannot happen for a generated edge; never panic
	}
	return path
}

// bfsPath returns the steps from `from` to `to` over squares that are not
// walls and not boxes; nil when unreachable.
func (s *solver) bfsPath(from, to int, occ map[int]bool) [][2]int {
	if from == to {
		return nil
	}
	prev := map[int]int{from: -1}
	queue := []int{from}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		if i == to {
			break
		}
		x, y := i%s.w, i/s.w
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= s.w || ny >= s.h {
				continue
			}
			j := ny*s.w + nx
			if _, ok := prev[j]; ok || s.wall[j] || occ[j] {
				continue
			}
			prev[j] = i
			queue = append(queue, j)
		}
	}
	if _, ok := prev[to]; !ok {
		return nil
	}
	var steps [][2]int
	for i := to; prev[i] >= 0; i = prev[i] {
		x, y := i%s.w, i/s.w
		px, py := prev[i]%s.w, prev[i]/s.w
		steps = append(steps, [2]int{x - px, y - py})
	}
	for i, j := 0, len(steps)-1; i < j; i, j = i+1, j-1 {
		steps[i], steps[j] = steps[j], steps[i]
	}
	return steps
}
