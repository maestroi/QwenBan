// Package solver finds a solution for a Sokoban level: an A* search over
// pushes with deadlock pruning (static dead squares, freeze deadlocks) and an
// admissible heuristic (min-cost box-to-goal matching over per-goal push
// distances). It returns the solution as Sokoban letters l u r d, upper case
// where a box is pushed. Pure logic: no terminal, no I/O.
package solver

import (
	"container/heap"
	"errors"
	"fmt"
	"math"
	"sort"

	"qwenban/sokoban"
)

// ErrNoSolution reports a level (or a position) that cannot be solved.
var ErrNoSolution = errors.New("no solution")

// maxExpansions bounds the search so pathological input fails with an error
// instead of running forever; real puzzles are far below it.
const maxExpansions = 8000000

// Push is one push: the box's square before the push (0-based row and column)
// and the direction it is pushed in.
type Push struct {
	Row, Col int
	Dir      sokoban.Move
}

// Solution is a solved level: Moves is the full move string (l u r d, upper
// case for pushes, replayable by the game), First is the first push, for the
// hint feature.
type Solution struct {
	Moves string
	First Push
}

// dirs: (dr, dc) per sokoban.Move (Up, Down, Left, Right).
var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// moveOf returns the move with the given delta.
func moveOf(dr, dc int) sokoban.Move {
	for i := range dirs {
		if dirs[i][0] == dr && dirs[i][1] == dc {
			return sokoban.Move(i)
		}
	}
	panic("bad direction")
}

// letters renders moves as Sokoban letters.
var letters = "udlr"

// Solve finds a solution for the level given as rows of standard Sokoban
// characters ('#', '@', '+', '$', '*', '.', ' '). It returns ErrNoSolution
// when the level cannot be solved, or an error on malformed rows.
func Solve(rows []string) (Solution, error) {
	s, st, err := newSearch(rows)
	if err != nil {
		return Solution{}, err
	}
	return s.run(st)
}

// PushFrom finds the next push from an arbitrary position (rows may show the
// player and boxes anywhere). It returns ErrNoSolution when the position
// cannot be solved any more.
func PushFrom(rows []string) (Push, error) {
	sol, err := Solve(rows)
	if err != nil {
		return Push{}, err
	}
	return sol.First, nil
}

// search holds the level's static data and searches over states.
type search struct {
	h, w     int
	wall     []bool
	goal     []bool
	dead     []bool  // squares a box pushed onto can never reach a goal
	goalDist [][]int // per goal square: push distance of every square to it
	boxes    []bool  // the current box set (set before a freeze check)
	stamp    []int   // freeze-chain marks, compared against gen
	gen      int
	bstamp   []int // box marks for the BFS routines, compared against bgen
	bgen     int
	big      int // "no assignment" cost in the matching
}

// state is one search state: sorted box squares and the player's square.
type state struct {
	boxes  []int
	player int
}

type node struct {
	parent int // index into nodes, -1 for the root
	boxes  []int
	player int // player square after this node's push (root: start square)
	push   Push
	g      int // pushes made
}

func newSearch(rows []string) (*search, state, error) {
	if len(rows) == 0 {
		return nil, state{}, fmt.Errorf("empty level")
	}
	w := len(rows[0])
	for _, r := range rows {
		if len(r) != w {
			return nil, state{}, fmt.Errorf("ragged level")
		}
	}
	h := len(rows)
	n := h * w
	s := &search{h: h, w: w,
		wall: make([]bool, n), goal: make([]bool, n), dead: make([]bool, n),
		stamp: make([]int, n), bstamp: make([]int, n), big: 1 << 20}
	st := state{player: -1}
	for r, row := range rows {
		for c, ch := range row {
			i := r*w + c
			switch ch {
			case '#':
				s.wall[i] = true
			case '.':
				s.goal[i] = true
			case '$':
				st.boxes = append(st.boxes, i)
			case '*':
				st.boxes = append(st.boxes, i)
				s.goal[i] = true
			case '@':
				if st.player >= 0 {
					return nil, state{}, fmt.Errorf("more than one player")
				}
				st.player = i
			case '+':
				if st.player >= 0 {
					return nil, state{}, fmt.Errorf("more than one player")
				}
				st.player = i
				s.goal[i] = true
			case ' ':
			default:
				return nil, state{}, fmt.Errorf("invalid level character %q", ch)
			}
		}
	}
	if st.player < 0 {
		return nil, state{}, fmt.Errorf("no player in level")
	}
	sort.Ints(st.boxes)
	s.precompute()
	return s, st, nil
}

// precompute computes the dead squares and the per-goal push distances.
func (s *search) precompute() {
	h, w, n := s.h, s.w, s.h*s.w

	// Dead squares: squares a box pushed onto can never reach a goal.
	// Reverse reachability: square p can reach a goal if p is a goal, or a
	// box at q = p-d can be pushed onto p (the player square q-d is not a
	// wall). Iterate to a fixpoint.
	can := make([]bool, n)
	queue := make([]int, 0, n)
	for i := range s.goal {
		if s.goal[i] {
			can[i] = true
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		pr, pc := p/w, p%w
		for d := 0; d < 4; d++ {
			qr, qc := pr+dirs[d][0], pc+dirs[d][1] // the box comes from q
			if qr < 0 || qr >= h || qc < 0 || qc >= w {
				continue
			}
			q := qr*w + qc
			sr, sc := qr+dirs[d][0], qc+dirs[d][1] // the player stands at q-d
			if sr < 0 || sr >= h || sc < 0 || sc >= w || s.wall[sr*w+sc] {
				continue
			}
			if !can[q] {
				can[q] = true
				queue = append(queue, q)
			}
		}
	}
	for i := range s.dead {
		s.dead[i] = !s.wall[i] && !s.goal[i] && !can[i]
	}

	// Per-goal push distances: a box at p moves to p+d when p+d and p-d are
	// not walls (player and other boxes ignored: an admissible lower bound).
	s.goalDist = make([][]int, n)
	for i := range s.goal {
		if s.goal[i] {
			s.goalDist[i] = s.bfsTo(i)
		}
	}
}

// bfsTo returns the push distance of every square to target in the box-move
// graph (math.MaxInt32 = unreachable for a box).
func (s *search) bfsTo(target int) []int {
	n := s.h * s.w
	dis := make([]int, n)
	for i := range dis {
		dis[i] = math.MaxInt32
	}
	dis[target] = 0
	queue := []int{target}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		pr, pc := p/s.w, p%s.w
		for d := 0; d < 4; d++ {
			tr, tc := pr+dirs[d][0], pc+dirs[d][1]
			sr, sc := pr-dirs[d][0], pc-dirs[d][1]
			if tr < 0 || tr >= s.h || tc < 0 || tc >= s.w || sr < 0 || sr >= s.h || sc < 0 || sc >= s.w {
				continue
			}
			t, q := tr*s.w+tc, sr*s.w+sc
			if s.wall[t] || s.wall[q] {
				continue
			}
			if dis[t] > dis[p]+1 {
				dis[t] = dis[p] + 1
				queue = append(queue, t)
			}
		}
	}
	return dis
}

// setBoxes marks the current box set for the freeze check.
func (s *search) setBoxes(boxes []int) {
	s.boxes = make([]bool, len(s.wall))
	for _, b := range boxes {
		s.boxes[b] = true
	}
}

// frozen reports whether the box at p (off its goal) is frozen: blocked along
// both axes by walls or other frozen boxes. A revisit inside one chain is a
// cycle of off-goal boxes, which is a deadlock (treated as frozen); boxes on
// goals never block, since they can be pushed back off.
func (s *search) frozen(p int) bool {
	s.gen++
	h := s.blocked(p, 0)
	s.gen++
	v := s.blocked(p, 1)
	return h && v
}

// blocked reports whether the box at q is blocked along axis (0 horizontal,
// 1 vertical): walls (or the border) at its sides, or boxes at its sides that
// are blocked along the other axis.
func (s *search) blocked(q, axis int) bool {
	if s.stamp[q] == s.gen {
		return true // already in this chain: a cycle counts as frozen
	}
	s.stamp[q] = s.gen
	r, c := q/s.w, q%s.w
	l, rt := q-1, q+1
	if axis == 1 {
		l, rt = q-s.w, q+s.w
	}
	if (axis == 0 && (c == 0 || c == s.w-1)) || (axis == 1 && (r == 0 || r == s.h-1)) {
		return true // the border is wall
	}
	if s.wall[l] || s.wall[rt] {
		return true
	}
	other := 1 - axis
	if s.boxes[l] && !s.goal[l] && s.blocked(l, other) {
		return true
	}
	if s.boxes[rt] && !s.goal[rt] && s.blocked(rt, other) {
		return true
	}
	return false
}

// heuristic returns a lower bound on the pushes left: the min-cost matching
// of boxes to distinct goals over per-goal push distances.
func (s *search) heuristic(boxes []int) int {
	n := len(boxes)
	if n == 0 {
		return 0
	}
	var goals []int
	for i := range s.goal {
		if s.goal[i] {
			goals = append(goals, i)
		}
	}
	m := len(goals)
	if m == 0 {
		return s.big * n
	}
	cost := make([][]int, n)
	for bi, b := range boxes {
		cost[bi] = make([]int, m)
		for gi, g := range goals {
			d := s.goalDist[g][b]
			if d >= math.MaxInt32 {
				cost[bi][gi] = s.big
			} else {
				cost[bi][gi] = d
			}
		}
	}
	total := hungarian(cost, n, m)
	if total >= s.big {
		return s.big * n // some box cannot reach any goal
	}
	return total
}

// hungarian returns the minimum cost of assigning the n rows to distinct
// columns (n <= m) of cost; values >= big are effectively forbidden.
func hungarian(cost [][]int, n, m int) int {
	const inf = int64(math.MaxInt32) * 4
	u := make([]int64, n+1)
	v := make([]int64, m+1)
	p := make([]int, m+1) // p[j] = row assigned to column j (1-based), 0 = none
	way := make([]int, m+1)
	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]int64, m+1)
		used := make([]bool, m+1)
		for j := range minv {
			minv[j] = inf
		}
		for {
			used[j0] = true
			i0 := p[j0]
			delta := int64(math.MaxInt64)
			j1 := -1
			for j := 1; j <= m; j++ {
				if used[j] {
					continue
				}
				cur := int64(cost[i0-1][j-1]) - u[i0] - v[j]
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
	total := 0
	for j := 1; j <= m; j++ {
		if p[j] != 0 {
			total += cost[p[j]-1][j-1]
		}
	}
	return total
}

// run searches from the start state and returns the solution.
func (s *search) run(start state) (Solution, error) {
	if s.allOnGoals(start.boxes) {
		return Solution{}, nil // already solved
	}
	nodes := []node{{parent: -1, boxes: append([]int(nil), start.boxes...), player: start.player, g: 0}}
	s.setBoxes(start.boxes)
	can := s.canonical(start.player, start.boxes)
	best := map[string]int{s.key(start.boxes, can): 0}
	hp := &openHeap{}
	heap.Init(hp)
	heap.Push(hp, openItem{f: s.heuristic(start.boxes), g: 0, idx: 0})

	solved := -1
	expansions := 0
	for hp.Len() > 0 && solved < 0 {
		top := heap.Pop(hp).(openItem)
		cur := nodes[top.idx]
		can := s.canonical(cur.player, cur.boxes)
		if best[s.key(cur.boxes, can)] != top.g {
			continue // stale heap entry
		}
		if s.allOnGoals(cur.boxes) {
			solved = top.idx
			break
		}
		expansions++
		if expansions > maxExpansions {
			return Solution{}, fmt.Errorf("search limit reached")
		}
		s.setBoxes(cur.boxes)
		reach := s.reachable(cur.player, cur.boxes)
		for _, ch := range s.children(cur, reach) {
			if !s.goal[ch.to] {
				s.setBoxes(ch.boxes)
				if s.frozen(ch.to) {
					continue // freeze deadlock on the pushed box
				}
			}
			f := top.g + 1 + s.heuristic(ch.boxes)
			can := s.canonical(ch.player, ch.boxes) // player after the push
			key := s.key(ch.boxes, can)
			if old, ok := best[key]; ok && old <= top.g+1 {
				continue
			}
			best[key] = top.g + 1
			nodes = append(nodes, node{parent: top.idx, boxes: ch.boxes, player: ch.player, push: ch.push, g: top.g + 1})
			heap.Push(hp, openItem{f: f, g: top.g + 1, idx: len(nodes) - 1})
		}
	}
	if solved < 0 {
		return Solution{}, ErrNoSolution
	}
	return s.reconstruct(nodes, solved)
}

// allOnGoals reports whether every box is on a goal.
func (s *search) allOnGoals(boxes []int) bool {
	for _, b := range boxes {
		if !s.goal[b] {
			return false
		}
	}
	return true
}

// child is one generated push: the new state plus where the box went.
type child struct {
	boxes  []int
	player int // the player's square after the push (where the box was)
	to     int // the square the box moved to
	push   Push
}

// children returns the states one push away from cur, given the squares the
// player can currently reach.
func (s *search) children(cur node, reach []bool) []child {
	var out []child
	for _, b := range cur.boxes {
		br, bc := b/s.w, b%s.w
		for d := 0; d < 4; d++ {
			dr, dc := dirs[d][0], dirs[d][1]
			pr, pc := br-dr, bc-dc // the player must stand here
			tr, tc := br+dr, bc+dc // the box goes here
			if pr < 0 || pr >= s.h || pc < 0 || pc >= s.w || tr < 0 || tr >= s.h || tc < 0 || tc >= s.w {
				continue
			}
			pp, tp := pr*s.w+pc, tr*s.w+tc
			if !reach[pp] || s.wall[tp] || s.isBox(tp, cur.boxes) || s.dead[tp] {
				continue
			}
			boxes := make([]int, 0, len(cur.boxes))
			for _, x := range cur.boxes {
				if x != b {
					boxes = append(boxes, x)
				}
			}
			boxes = append(boxes, tp)
			sort.Ints(boxes)
			out = append(out, child{boxes: boxes, player: b, to: tp,
				push: Push{Row: br, Col: bc, Dir: moveOf(dr, dc)}})
		}
	}
	return out
}

func (s *search) isBox(i int, boxes []int) bool {
	for _, b := range boxes {
		if b == i {
			return true
		}
	}
	return false
}

// reachable marks the squares the player can walk to from p, avoiding walls
// and the given boxes.
func (s *search) reachable(p int, boxes []int) []bool {
	s.bgen++
	mark := make([]bool, len(s.wall))
	for _, b := range boxes {
		mark[b] = true
	}
	mark[p] = false
	seen := make([]bool, len(s.wall))
	seen[p] = true
	queue := []int{p}
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		qr, qc := q/s.w, q%s.w
		for d := 0; d < 4; d++ {
			r, c := qr+dirs[d][0], qc+dirs[d][1]
			if r < 0 || r >= s.h || c < 0 || c >= s.w {
				continue
			}
			t := r*s.w + c
			if seen[t] || mark[t] || s.wall[t] {
				continue
			}
			seen[t] = true
			queue = append(queue, t)
		}
	}
	return seen
}

// canonical returns the smallest square reachable by the player from p
// (state normalisation for the search key).
func (s *search) canonical(p int, boxes []int) int {
	seen := s.reachable(p, boxes)
	can := p
	for i := range seen {
		if seen[i] && i < can {
			can = i
		}
	}
	return can
}

// key encodes a state (sorted boxes + canonical player) as a map key.
func (s *search) key(boxes []int, can int) string {
	buf := make([]byte, 0, 2*(len(boxes)+1))
	for _, b := range boxes {
		buf = append(buf, byte(b), byte(b>>8))
	}
	buf = append(buf, byte(can), byte(can>>8))
	return string(buf)
}

// reconstruct walks the parent chain back to the root and renders the moves:
// the walk between two pushes (lower case) plus the push itself (upper case).
func (s *search) reconstruct(nodes []node, solved int) (Solution, error) {
	var chain []int
	for i := solved; i >= 0; i = nodes[i].parent {
		chain = append(chain, i)
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	if len(chain) < 2 {
		return Solution{}, fmt.Errorf("no pushes in solution") // unreachable: root is not solved
	}
	var moves []byte
	player := nodes[chain[0]].player
	boxes := nodes[chain[0]].boxes
	for k := 1; k < len(chain); k++ {
		n := nodes[chain[k]]
		dr, dc := 0, 0
		switch n.push.Dir {
		case sokoban.Up:
			dr = -1
		case sokoban.Down:
			dr = 1
		case sokoban.Left:
			dc = -1
		case sokoban.Right:
			dc = 1
		}
		box := n.push.Row*s.w + n.push.Col
		stand := box - dr*s.w - dc // the square the player pushes from
		path, err := s.walkPath(player, stand, boxes)
		if err != nil {
			return Solution{}, err
		}
		moves = append(moves, path...)
		moves = append(moves, upperLetter(n.push.Dir))
		player = box // after the push the player stands where the box was
		boxes = n.boxes
	}
	return Solution{Moves: string(moves), First: nodes[chain[1]].push}, nil
}

// upperLetter returns the push letter (upper case) of a move.
func upperLetter(m sokoban.Move) byte {
	b := letters[m]
	return b - 32 // 'a'..'d' -> 'A'..'D'
}

// walkPath returns the lower-case move letters from a to b, avoiding walls
// and the given boxes.
func (s *search) walkPath(a, b int, boxes []int) (string, error) {
	if a == b {
		return "", nil
	}
	n := s.h * s.w
	prev := make([]int, n)
	seen := make([]bool, n)
	mark := make([]bool, n)
	for _, x := range boxes {
		mark[x] = true
	}
	seen[a] = true
	queue := []int{a}
	found := false
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p == b {
			found = true
			break
		}
		pr, pc := p/s.w, p%s.w
		for d := 0; d < 4; d++ {
			r, c := pr+dirs[d][0], pc+dirs[d][1]
			if r < 0 || r >= s.h || c < 0 || c >= s.w {
				continue
			}
			q := r*s.w + c
			if seen[q] || mark[q] || s.wall[q] {
				continue
			}
			seen[q] = true
			prev[q] = p
			queue = append(queue, q)
		}
	}
	if !found {
		return "", fmt.Errorf("no walk between %d and %d", a, b)
	}
	var path []byte
	for p := b; p != a; p = prev[p] {
		q := prev[p]
		dr, dc := p/s.w-q/s.w, p%s.w-q%s.w
		path = append(path, letters[moveOf(dr, dc)])
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return string(path), nil
}

// openItem is one A* open-set entry: f = g + heuristic, g breaks ties.
type openItem struct{ f, g, idx int }

type openHeap []openItem

func (h openHeap) Len() int { return len(h) }
func (h openHeap) Less(i, j int) bool {
	return h[i].f < h[j].f || (h[i].f == h[j].f && h[i].g > h[j].g)
}
func (h openHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *openHeap) Push(x any) { *h = append(*h, x.(openItem)) }
func (h *openHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}
