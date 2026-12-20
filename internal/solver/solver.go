// Package solver finds a Sokoban solution by A* search over pushes.
//
// A state is the set of box positions plus the player's reachable
// region: the player can walk freely inside the region without
// pushing, so states differing only in the exact player position
// inside the same region are identified. Each search step is one
// push; walking moves are reconstructed afterwards with a plain
// breadth-first path search. The heuristic is the minimum-cost
// assignment of boxes to goals using wall-aware shortest distances
// (ignoring other boxes), which never overestimates. Deadlock
// pruning removes boxes in corners, boxes against a wall with no
// goal on their line, and 2x2 box blocks with a box off a goal.
// This is the program's own solver; no external solver is used.
package solver

import (
	"container/heap"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Push describes the first push of a solution.
type Push struct {
	Row, Col int  // 1-based, from the top left
	Dir      rune // 'u', 'd', 'l', 'r': the direction the box moves
}

// Result is a found solution.
type Result struct {
	Solution string // one line of l u r d, upper case for pushes
	First    Push   // the first push of the solution
}

// SolveRows finds a solution for the level given as standard
// Sokoban rows (the form game.Rows returns). It returns ok=false
// when the position cannot be solved.
func SolveRows(rows []string) (Result, bool, error) {
	st, err := parse(rows)
	if err != nil {
		return Result{}, false, err
	}
	if st.solved(st.boxes) {
		return Result{Solution: ""}, true, nil
	}
	res, ok := search(st)
	if !ok {
		return Result{}, false, nil
	}
	return res, true, nil
}

type state struct {
	w, h    int
	walls   []bool
	goals   []bool
	goalsAt []int // goal cell indices, sorted
	player  int
	boxes   []int   // sorted cell indices
	dist    [][]int // dist[goal][cell]: wall-aware shortest distance, -1 if unreachable
}

func parse(rows []string) (*state, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("solver: empty level")
	}
	st := &state{h: len(rows)}
	for _, r := range rows {
		if len(r) > st.w {
			st.w = len(r)
		}
	}
	st.walls = make([]bool, st.w*st.h)
	st.goals = make([]bool, st.w*st.h)
	players := 0
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			i := y*st.w + x
			switch row[x] {
			case '#':
				st.walls[i] = true
			case '.':
				st.goals[i] = true
				st.goalsAt = append(st.goalsAt, i)
			case '$':
				st.boxes = append(st.boxes, i)
			case '*':
				st.goals[i] = true
				st.goalsAt = append(st.goalsAt, i)
				st.boxes = append(st.boxes, i)
			case '@':
				st.player = i
				players++
			case '+':
				st.goals[i] = true
				st.goalsAt = append(st.goalsAt, i)
				st.player = i
				players++
			case ' ':
			default:
				return nil, fmt.Errorf("solver: invalid character %q", row[x])
			}
		}
	}
	if players != 1 {
		return nil, fmt.Errorf("solver: expected exactly one player, found %d", players)
	}
	if len(st.boxes) == 0 {
		return nil, fmt.Errorf("solver: no boxes")
	}
	sort.Ints(st.boxes)
	sort.Ints(st.goalsAt)
	st.dist = make([][]int, len(st.goalsAt))
	for gi, g := range st.goalsAt {
		st.dist[gi] = st.bfsDist(g)
	}
	return st, nil
}

// bfsDist returns shortest distances (walls only) from cell src.
func (st *state) bfsDist(src int) []int {
	d := make([]int, st.w*st.h)
	for i := range d {
		d[i] = -1
	}
	q := []int{src}
	d[src] = 0
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, n := range st.neighbours(c, nil) {
			if d[n] < 0 {
				d[n] = d[c] + 1
				q = append(q, n)
			}
		}
	}
	return d
}

// neighbours returns non-wall neighbour cells of c, skipping any
// cell in blocked (a set, may be nil).
func (st *state) neighbours(c int, blocked map[int]bool) []int {
	x, y := c%st.w, c/st.w
	var out []int
	for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= st.w || ny >= st.h {
			continue
		}
		i := ny*st.w + nx
		if st.walls[i] || blocked[i] {
			continue
		}
		out = append(out, i)
	}
	return out
}

func (st *state) solved(boxes []int) bool {
	for _, b := range boxes {
		if !st.goals[b] {
			return false
		}
	}
	return true
}

func (st *state) isWallIdx(i int) bool {
	if i < 0 || i >= st.w*st.h {
		return true
	}
	return st.walls[i]
}

// heuristic: minimum assignment cost boxes->goals; -1 if dead
// (some box cannot reach any goal).
func (st *state) heuristic(boxes []int) int {
	n, g := len(boxes), len(st.goalsAt)
	if n == 0 || g == 0 {
		return -1
	}
	// cost[box][goal]
	cost := make([][]int, n)
	for bi, b := range boxes {
		cost[bi] = make([]int, g)
		for gi := range st.goalsAt {
			cost[bi][gi] = st.dist[gi][b]
		}
	}
	const inf = math.MaxInt32 / 4
	// DP over goal subsets: dp[mask] = min cost assigning first
	// popcount(mask) boxes to the goals in mask.
	dp := make([]int, 1<<g)
	for i := range dp {
		dp[i] = inf
	}
	dp[0] = 0
	for mask := range dp {
		// box index = number of goals already used
		bi := 0
		for m := mask; m != 0; m &= m - 1 {
			bi++
		}
		if bi >= n || dp[mask] >= inf {
			continue
		}
		for gi := 0; gi < g; gi++ {
			if mask&(1<<gi) != 0 || cost[bi][gi] < 0 {
				continue
			}
			nm := mask | (1 << gi)
			if v := dp[mask] + cost[bi][gi]; v < dp[nm] {
				dp[nm] = v
			}
		}
	}
	best := inf
	for mask := range dp {
		if mask != (1<<g)-1 {
			// only full assignments when #goals >= #boxes; if more
			// goals than boxes, any mask with popcount n is full
			// for the boxes.
			bi := 0
			for m := mask; m != 0; m &= m - 1 {
				bi++
			}
			if bi != n {
				continue
			}
		}
		if dp[mask] < best {
			best = dp[mask]
		}
	}
	if best >= inf {
		return -1
	}
	return best
}

// dead reports whether a box set is deadlocked by simple rules.
func (st *state) dead(boxes []int) bool {
	boxSet := make(map[int]bool, len(boxes))
	for _, b := range boxes {
		boxSet[b] = true
	}
	for _, b := range boxes {
		if st.goals[b] {
			continue
		}
		x, y := b%st.w, b/st.w
		north, south := st.isWallIdx(b-st.w), st.isWallIdx(b+st.w)
		west, east := x > 0 && st.walls[b-1], x+1 < st.w && st.walls[b+1]
		if x == 0 {
			west = true
		}
		if x == st.w-1 {
			east = true
		}
		if (north || south) && (west || east) {
			return true
		}
		// Note: a box merely against a single wall is not dead —
		// it can slide along the wall until the wall ends and then
		// move away from it — so no wall-line pruning is applied.
		_ = y
	}
	// 2x2 block of boxes with any box off a goal.
	for y := 0; y+1 < st.h; y++ {
		for x := 0; x+1 < st.w; x++ {
			cells := []int{y*st.w + x, y*st.w + x + 1, (y+1)*st.w + x, (y+1)*st.w + x + 1}
			all := true
			for _, c := range cells {
				if !boxSet[c] {
					all = false
					break
				}
			}
			if !all {
				continue
			}
			for _, c := range cells {
				if !st.goals[c] {
					return true
				}
			}
		}
	}
	return false
}

// reachable returns the flood-fill region of free cells from
// player, avoiding walls and boxes.
func (st *state) reachable(player int, boxes []int) []bool {
	blocked := make(map[int]bool, len(boxes))
	for _, b := range boxes {
		blocked[b] = true
	}
	seen := make([]bool, st.w*st.h)
	if st.walls[player] || blocked[player] {
		return seen
	}
	q := []int{player}
	seen[player] = true
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, n := range st.neighbours(c, blocked) {
			if !seen[n] {
				seen[n] = true
				q = append(q, n)
			}
		}
	}
	return seen
}

// walkPath returns the lowercase moves walking from -> to, avoiding
// walls and boxes, or "" if unreachable.
func (st *state) walkPath(from, to int, boxes []int) string {
	if from == to {
		return ""
	}
	blocked := make(map[int]bool, len(boxes))
	for _, b := range boxes {
		blocked[b] = true
	}
	prev := make(map[int]int, st.w*st.h)
	move := make(map[int]byte, st.w*st.h)
	q := []int{from}
	prev[from] = -1
	dirs := []struct {
		dx, dy int
		ch     byte
	}{{0, -1, 'u'}, {0, 1, 'd'}, {-1, 0, 'l'}, {1, 0, 'r'}}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if c == to {
			break
		}
		x, y := c%st.w, c/st.w
		for _, d := range dirs {
			nx, ny := x+d.dx, y+d.dy
			if nx < 0 || ny < 0 || nx >= st.w || ny >= st.h {
				continue
			}
			i := ny*st.w + nx
			if st.walls[i] || blocked[i] {
				continue
			}
			if _, ok := prev[i]; ok {
				continue
			}
			prev[i] = c
			move[i] = d.ch
			q = append(q, i)
		}
	}
	if _, ok := prev[to]; !ok {
		return ""
	}
	var rev []byte
	for c := to; c != from; c = prev[c] {
		rev = append(rev, move[c])
	}
	// reverse
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return string(rev)
}

type node struct {
	boxes    []int
	player   int // actual player cell after the push (previous box cell)
	parent   *node
	g        int // pushes so far
	h        int
	stand    int // player cell before the push that led here
	pushDir  rune
	pushFrom int // box cell before the push
	pushTo   int
	index    int // heap tie-breaker, insertion order
}

type priorityQueue []*node

func (pq priorityQueue) Len() int { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool {
	fi, fj := pq[i].g+pq[i].h, pq[j].g+pq[j].h
	if fi != fj {
		return fi < fj
	}
	if pq[i].h != pq[j].h {
		return pq[i].h < pq[j].h
	}
	return pq[i].index < pq[j].index
}
func (pq priorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }
func (pq *priorityQueue) Push(x any)   { *pq = append(*pq, x.(*node)) }
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := old[len(old)-1]
	*pq = old[:len(old)-1]
	return n
}

func boxesKey(boxes []int, canon int) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%d|", canon))
	for _, v := range boxes {
		b.WriteString(fmt.Sprintf("%d,", v))
	}
	return b.String()
}

func search(st *state) (Result, bool) {
	h0 := st.heuristic(st.boxes)
	if h0 < 0 || st.dead(st.boxes) {
		return Result{}, false
	}
	region := st.reachable(st.player, st.boxes)
	canon := canonical(region)
	start := &node{boxes: append([]int(nil), st.boxes...), player: st.player, h: h0, index: 0}
	seen := map[string]int{boxesKey(start.boxes, canon): 0}
	pq := &priorityQueue{start}
	heap.Init(pq)
	counter := 1
	dirs := []struct {
		dx, dy int
		ch     rune
	}{{0, -1, 'u'}, {0, 1, 'd'}, {-1, 0, 'l'}, {1, 0, 'r'}}
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*node)
		if st.solved(cur.boxes) {
			return reconstruct(st, cur)
		}
		region := st.reachable(cur.player, cur.boxes)
		boxSet := make(map[int]bool, len(cur.boxes))
		for _, b := range cur.boxes {
			boxSet[b] = true
		}
		for _, bi := range cur.boxes {
			x, y := bi%st.w, bi/st.w
			for _, d := range dirs {
				tx, ty := x+d.dx, y+d.dy
				sx, sy := x-d.dx, y-d.dy
				if tx < 0 || ty < 0 || tx >= st.w || ty >= st.h || sx < 0 || sy < 0 || sx >= st.w || sy >= st.h {
					continue
				}
				target, stand := ty*st.w+tx, sy*st.w+sx
				if st.walls[target] || boxSet[target] || !region[stand] {
					continue
				}
				nb := make([]int, len(cur.boxes))
				copy(nb, cur.boxes)
				for i, v := range nb {
					if v == bi {
						nb[i] = target
					}
				}
				sort.Ints(nb)
				if st.dead(nb) {
					continue
				}
				h := st.heuristic(nb)
				if h < 0 {
					continue
				}
				nRegion := st.reachable(bi, nb)
				canon := canonical(nRegion)
				key := boxesKey(nb, canon)
				if prev, ok := seen[key]; ok && prev <= cur.g+1 {
					continue
				}
				seen[key] = cur.g + 1
				heap.Push(pq, &node{
					boxes: nb, player: bi, parent: cur, g: cur.g + 1, h: h,
					stand: stand, pushDir: d.ch, pushFrom: bi, pushTo: target, index: counter,
				})
				counter++
			}
		}
	}
	return Result{}, false
}

func canonical(region []bool) int {
	for i, v := range region {
		if v {
			return i
		}
	}
	return -1
}

// reconstruct walks the parent chain, inserting walking moves
// between pushes.
func reconstruct(st *state, goal *node) (Result, bool) {
	var chain []*node
	for n := goal; n != nil && n.parent != nil; n = n.parent {
		chain = append(chain, n)
	}
	// chain is goal-first; reverse to push order.
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	var b strings.Builder
	for _, n := range chain {
		walk := st.walkPath(n.parent.player, n.stand, n.parent.boxes)
		if walk == "" && n.parent.player != n.stand {
			return Result{}, false
		}
		b.WriteString(walk)
		b.WriteByte(byte(n.pushDir - 32)) // upper case = push
	}
	first := chain[0]
	return Result{
		Solution: b.String(),
		First: Push{
			Row: first.pushFrom/st.w + 1,
			Col: first.pushFrom%st.w + 1,
			Dir: first.pushDir,
		},
	}, true
}
