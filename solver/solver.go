// Package solver finds Sokoban solutions with the program's own search:
// A* over box positions (a push-state is the sorted box cells plus the
// player's reachable region), guided by a minimum-cost matching heuristic
// (boxes to goals, distances over the wall-only grid) and pruned with
// deadlock tests (statically dead squares and frozen boxes). The result
// is one line of l/u/r/d letters, upper case where a box is pushed.
package solver

import (
	"container/heap"
	"encoding/binary"
	"sort"
	"strings"

	"qwenban/game"
)

// deltas row/column offsets per direction, like game.
var deltas = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// letters lower-case solution letter per direction.
var letters = [4]byte{'u', 'd', 'l', 'r'}

// inf marks "no path" in distances and costs.
const inf = 1 << 28

// maxExpansions caps the search: past it the puzzle is reported as
// unsolved rather than running forever (a few million expansions of a
// 10x10 board take seconds).
const maxExpansions = 1500000

// problem is a level prepared for search: walls, goals, dead squares,
// per-goal distances and the goal cells.
type problem struct {
	W, H      int
	walls     []bool
	goals     []bool
	dead      []bool
	goalCells []int
	goalDist  [][]int // goalDist[g][cell]: pushes of a box from cell to goal g, ignoring boxes
}

// newProblem prepares l; it returns nil when l cannot be solved at all
// (the number of boxes and goals differ).
func newProblem(l game.Level) *problem {
	if l.BoxCount() != l.GoalCount() {
		return nil
	}
	p := &problem{W: l.W, H: l.H, walls: make([]bool, l.W*l.H), goals: make([]bool, l.W*l.H)}
	for i := range p.walls {
		p.walls[i] = l.IsWall(i)
		p.goals[i] = l.IsGoal(i)
	}
	for i, g := range p.goals {
		if g {
			p.goalCells = append(p.goalCells, i)
		}
	}
	// Distances from every goal over the wall-only grid (a box walks any
	// non-wall neighbour; the player's position is ignored, which keeps
	// the distances a lower bound).
	p.goalDist = make([][]int, len(p.goalCells))
	reach := make([]bool, len(p.walls))
	for g, gc := range p.goalCells {
		dist := make([]int, len(p.walls))
		for i := range dist {
			dist[i] = inf
		}
		dist[gc] = 0
		queue := []int{gc}
		for len(queue) > 0 {
			c := queue[0]
			queue = queue[1:]
			for _, n := range p.neighbours(c) {
				if p.walls[n] || dist[n] <= dist[c]+1 {
					continue
				}
				dist[n] = dist[c] + 1
				queue = append(queue, n)
			}
		}
		p.goalDist[g] = dist
		for i, d := range dist {
			if d < inf {
				reach[i] = true
			}
		}
	}
	// Dead squares: not a goal and no goal reachable for a box.
	p.dead = make([]bool, len(p.walls))
	for i := range p.walls {
		p.dead[i] = !p.walls[i] && !p.goals[i] && !reach[i]
	}
	return p
}

// neighbours returns the in-board cells around c.
func (p *problem) neighbours(c int) []int {
	y, x := c/p.W, c%p.W
	var out []int
	if y > 0 {
		out = append(out, c-p.W)
	}
	if y < p.H-1 {
		out = append(out, c+p.W)
	}
	if x > 0 {
		out = append(out, c-1)
	}
	if x < p.W-1 {
		out = append(out, c+1)
	}
	return out
}

// solved reports whether every box is on a goal.
func (p *problem) solved(boxes []int) bool {
	for _, b := range boxes {
		if !p.goals[b] {
			return false
		}
	}
	return true
}

// match returns the minimum total distance of matching the boxes to the
// goals (one box per goal). ok is false when some box cannot reach any
// goal, which means the position cannot be solved.
func (p *problem) match(boxes []int) (int, bool) {
	n := len(boxes)
	if n == 0 {
		return 0, true
	}
	a := make([][]int, n)
	for j, b := range boxes {
		a[j] = make([]int, n)
		for g := range n {
			a[j][g] = p.goalDist[g][b]
		}
	}
	return minCostMatch(a, n)
}

// minCostMatch solves the assignment problem on the n×n matrix a and
// returns the minimum total cost; ok is false when no perfect matching
// avoids an infinite entry.
func minCostMatch(a [][]int, n int) (int, bool) {
	u := make([]int, n+1) // row potentials
	v := make([]int, n+1) // column potentials
	pj := make([]int, n+1)
	way := make([]int, n+1)
	for i := 1; i <= n; i++ {
		pj[0] = i
		j0 := 0
		minv := make([]int, n+1)
		used := make([]bool, n+1)
		for j := range minv {
			minv[j] = inf
		}
		for {
			used[j0] = true
			i0 := pj[j0]
			delta := inf
			j1 := 0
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
					u[pj[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if pj[j0] == 0 {
				break
			}
		}
		for j0 != 0 {
			j1 := way[j0]
			pj[j0] = pj[j1]
			j0 = j1
		}
	}
	total := 0
	for j := 1; j <= n; j++ {
		if pj[j] == 0 {
			return 0, false
		}
		total += a[pj[j]-1][j-1]
	}
	if total >= inf/2 {
		return 0, false
	}
	return total, true
}

// frozen reports whether a box at c can never be pushed again: blocked
// on both axes, where an axis is blocked by walls at its ends or by a
// box on it that is itself blocked on the other axis (the standard
// freeze-deadlock test; a cycle in the chain counts as blocked).
func (p *problem) frozen(c int, boxSet []bool) bool {
	seen := make([]bool, len(p.walls))
	seen[c] = true
	r := p.hBlocked(c, boxSet, seen) && p.vBlocked(c, boxSet, seen)
	seen[c] = false
	return r
}

func (p *problem) hBlocked(c int, boxSet []bool, seen []bool) bool {
	_, x := c/p.W, c%p.W
	if x == 0 || p.walls[c-1] || x == p.W-1 || p.walls[c+1] {
		return true
	}
	if boxSet[c-1] {
		if seen[c-1] {
			return true
		}
		seen[c-1] = true
		r := p.vBlocked(c-1, boxSet, seen)
		seen[c-1] = false
		if r {
			return true
		}
	}
	if boxSet[c+1] {
		if seen[c+1] {
			return true
		}
		seen[c+1] = true
		r := p.vBlocked(c+1, boxSet, seen)
		seen[c+1] = false
		if r {
			return true
		}
	}
	return false
}

func (p *problem) vBlocked(c int, boxSet []bool, seen []bool) bool {
	y := c / p.W
	if y == 0 || p.walls[c-p.W] || y == p.H-1 || p.walls[c+p.W] {
		return true
	}
	if boxSet[c-p.W] {
		if seen[c-p.W] {
			return true
		}
		seen[c-p.W] = true
		r := p.hBlocked(c-p.W, boxSet, seen)
		seen[c-p.W] = false
		if r {
			return true
		}
	}
	if boxSet[c+p.W] {
		if seen[c+p.W] {
			return true
		}
		seen[c+p.W] = true
		r := p.hBlocked(c+p.W, boxSet, seen)
		seen[c+p.W] = false
		if r {
			return true
		}
	}
	return false
}

// reach floods the player's reachable region from start over the
// wall-only grid minus the boxes; it returns the region and the lowest
// cell of it (the state's canonical player position).
func (p *problem) reach(start int, boxSet []bool) ([]bool, int) {
	region := make([]bool, len(p.walls))
	region[start] = true
	minCell := start
	queue := []int{start}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, n := range p.neighbours(c) {
			if p.walls[n] || boxSet[n] || region[n] {
				continue
			}
			region[n] = true
			if n < minCell {
				minCell = n
			}
			queue = append(queue, n)
		}
	}
	return region, minCell
}

// pushStep is one recorded push: the box's cell before the push and the
// direction it was pushed.
type pushStep struct {
	box int
	dir game.Dir
}

// node is one search state with the push that led to it.
type node struct {
	f, g   int
	key    string
	boxes  []int
	player int
	parent *node
	step   pushStep
}

type nodeHeap []*node

func (h nodeHeap) Len() int { return len(h) }
func (h nodeHeap) Less(i, j int) bool {
	if h[i].f != h[j].f {
		return h[i].f < h[j].f
	}
	if h[i].g != h[j].g {
		return h[i].g > h[j].g // prefer the deeper state on a tie
	}
	return h[i].key < h[j].key // deterministic order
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

// encodeKey is a unique string for a state: the number of boxes, the
// sorted box cells and the canonical player cell, as varints.
func encodeKey(boxes []int, rep int) string {
	b := make([]byte, 0, 2*len(boxes)+8)
	b = binary.AppendVarint(b, int64(len(boxes)))
	for _, x := range boxes {
		b = binary.AppendVarint(b, int64(x))
	}
	b = binary.AppendVarint(b, int64(rep))
	return string(b)
}

// Solve returns a solution for l as one line of l/u/r/d letters (upper
// case where a box is pushed); ok is false when no solution was found.
func Solve(l game.Level) (string, bool) {
	return SolveFrom(l, l.Boxes(), l.Player())
}

// SolveFrom solves from the position boxes/player (the hint key asks
// for the rest of the solution from wherever the player stands).
func SolveFrom(l game.Level, boxes []int, player int) (string, bool) {
	p := newProblem(l)
	if p == nil {
		return "", false
	}
	start := append([]int(nil), boxes...)
	sort.Ints(start)
	if p.solved(start) {
		return "", true
	}
	h0, ok := p.match(start)
	if !ok {
		return "", false
	}
	boxSet := make([]bool, len(p.walls))
	for _, b := range start {
		boxSet[b] = true
	}
	_, rep := p.reach(player, boxSet)
	root := &node{g: 0, f: h0, key: encodeKey(start, rep), boxes: start, player: player}
	best := map[string]int{root.key: 0}
	open := make(nodeHeap, 0, 1024)
	heap.Init(&open)
	heap.Push(&open, root)
	expanded := 0
	for open.Len() > 0 {
		if expanded >= maxExpansions {
			return "", false
		}
		n := heap.Pop(&open).(*node)
		expanded++
		if p.solved(n.boxes) {
			var pushes []pushStep
			for cur := n; cur.parent != nil; cur = cur.parent {
				pushes = append(pushes, cur.step)
			}
			for i, j := 0, len(pushes)-1; i < j; i, j = i+1, j-1 {
				pushes[i], pushes[j] = pushes[j], pushes[i]
			}
			return p.replay(start, player, pushes)
		}
		boxSet := make([]bool, len(p.walls))
		for _, b := range n.boxes {
			boxSet[b] = true
		}
		region, _ := p.reach(n.player, boxSet)
		for _, b := range n.boxes {
			by, bx := b/p.W, b%p.W
			for d := range deltas {
				dy, dx := deltas[d][0], deltas[d][1]
				fy, fx := by-dy, bx-dx
				ty, tx := by+dy, bx+dx
				if fy < 0 || fy >= p.H || fx < 0 || fx >= p.W || ty < 0 || ty >= p.H || tx < 0 || tx >= p.W {
					continue
				}
				from, to := fy*p.W+fx, ty*p.W+tx
				if !region[from] || p.walls[to] || boxSet[to] || p.dead[to] {
					continue
				}
				// the position after the push: the box moved from b to to
				newSet := make([]bool, len(p.walls))
				for _, x := range n.boxes {
					if x != b {
						newSet[x] = true
					}
				}
				newSet[to] = true
				if !p.goals[to] && p.frozen(to, newSet) {
					continue
				}
				newBoxes := make([]int, 0, len(n.boxes))
				for _, x := range n.boxes {
					if x != b {
						newBoxes = append(newBoxes, x)
					}
				}
				newBoxes = append(newBoxes, to)
				sort.Ints(newBoxes)
				h2, ok := p.match(newBoxes)
				if !ok {
					continue
				}
				_, rep := p.reach(b, newSet)
				key := encodeKey(newBoxes, rep)
				g2 := n.g + 1
				if old, ok := best[key]; ok && old <= g2 {
					continue
				}
				best[key] = g2
				heap.Push(&open, &node{f: g2 + h2, g: g2, key: key, boxes: newBoxes, player: b, parent: n, step: pushStep{box: b, dir: game.Dir(d)}})
			}
		}
	}
	return "", false
}

// replay walks the player between the recorded pushes and returns the
// move letters: walks lower case, pushes upper case.
func (p *problem) replay(boxes []int, player int, pushes []pushStep) (string, bool) {
	var b strings.Builder
	boxSet := make([]bool, len(p.walls))
	for _, x := range boxes {
		boxSet[x] = true
	}
	for _, pu := range pushes {
		dy, dx := deltas[pu.dir][0], deltas[pu.dir][1]
		by, bx := pu.box/p.W, pu.box%p.W
		from := (by-dy)*p.W + bx - dx
		path, ok := p.path(player, from, boxSet)
		if !ok {
			return "", false
		}
		for _, d := range path {
			b.WriteByte(letters[d])
		}
		b.WriteByte(letters[pu.dir] - 32) // upper case: this move pushes
		boxSet[pu.box] = false
		boxSet[(by+dy)*p.W+bx+dx] = true
		player = pu.box
	}
	return b.String(), true
}

// path BFS-es the player from start to goal over the wall-only grid
// minus the boxes and returns the direction of every step.
func (p *problem) path(start, goal int, boxSet []bool) ([]game.Dir, bool) {
	if start == goal {
		return nil, true
	}
	prev := make([]int, len(p.walls))
	dir := make([]game.Dir, len(p.walls))
	for i := range prev {
		prev[i] = -1
	}
	prev[start] = start
	queue := []int{start}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if c == goal {
			break
		}
		for _, n := range p.neighbours(c) {
			if p.walls[n] || boxSet[n] || prev[n] >= 0 {
				continue
			}
			prev[n] = c
			dy, dx := n/p.W-c/p.W, n%p.W-c%p.W
			switch {
			case dy == -1:
				dir[n] = game.Up
			case dy == 1:
				dir[n] = game.Down
			case dx == -1:
				dir[n] = game.Left
			default:
				dir[n] = game.Right
			}
			queue = append(queue, n)
		}
	}
	if prev[goal] < 0 {
		return nil, false
	}
	var out []game.Dir
	for c := goal; prev[c] != c; c = prev[c] {
		out = append(out, dir[c])
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, true
}

// FirstPush returns the box the solver would push next from the
// position boxes/player and the direction, or ok=false when the
// position cannot be solved any more.
func FirstPush(l game.Level, boxes []int, player int) (int, game.Dir, bool) {
	moves, ok := SolveFrom(l, boxes, player)
	if !ok {
		return 0, 0, false
	}
	w := l.W
	for i := 0; i < len(moves); i++ {
		c := moves[i]
		d, ok := game.DirFromLetter(c)
		if !ok {
			return 0, 0, false
		}
		step := deltas[d][0]*w + deltas[d][1]
		if c >= 'A' && c <= 'Z' { // a push: the box stands where the player steps
			return player + step, d, true
		}
		player += step
	}
	return 0, 0, false
}
