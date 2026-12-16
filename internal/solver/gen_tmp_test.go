package solver

import (
	"errors"
	"os"
	"strings"
	"testing"

	"qwenban/internal/sokoban"
)

// Throwaway: generates what checks/m4.sh needs for level 1: follow-the-hints
// (per segment: hint line + WASD keys), a wrong-but-solvable push with the
// hint follow after it, and a short route to an unsolvable position.
func TestGenM4(t *testing.T) {
	data, err := os.ReadFile("../levels/testdata/000.txt")
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, ";") {
			if len(rows) > 0 {
				break
			}
			continue
		}
		rows = append(rows, line)
	}
	level := strings.Join(rows, "\n")
	newGame := func() *sokoban.Game {
		g, err := sokoban.NewLevel(level)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}

	type seg struct{ hint, keys string }
	// follow: press h at the current state, walk to the named push, push it;
	// repeat until solved.
	follow := func(g *sokoban.Game) ([]seg, *sokoban.Game) {
		var segs []seg
		for {
			steps, err := Solve(g.Board())
			if err != nil {
				t.Fatalf("solve: %v", err)
			}
			if len(steps) == 0 {
				return segs, g
			}
			var st Step
			for _, s := range steps {
				if s.Push {
					st = s
					break
				}
			}
			bd := g.Board()
			wr, wc := st.Box.R, st.Box.C
			switch st.Dir {
			case sokoban.Up:
				wr++
			case sokoban.Down:
				wr--
			case sokoban.Left:
				wc++
			case sokoban.Right:
				wc--
			}
			walk := bfsWalk(bd, wr, wc)
			segs = append(segs, seg{hint: hintLine(g, st), keys: walk + wasd(st.Dir)})
			for i := 0; i < len(walk); i++ {
				g.Move(wasdDir(walk[i]))
			}
			g.Move(st.Dir)
		}
	}

	segs, g := follow(newGame())
	for i, s := range segs {
		t.Logf("FOLLOW seg %d: hint=%q keys=%q", i+1, s.hint, s.keys)
	}
	t.Logf("FOLLOW solved=%v moves=%d pushes=%d", g.Solved(), g.Moves(), g.Pushes())

	// Wrong-but-solvable: after two solution pushes, every legal push that
	// deviates and stays solvable.
	g2 := newGame()
	g2.Move(sokoban.Up)
	g2.Move(sokoban.Up)
	bd2 := g2.Board()
	var canon Step
	for _, s := range mustSolve(t, g2) {
		if s.Push {
			canon = s
			break
		}
	}
	found := false
	for _, b := range bd2.Boxes {
		for di := 0; di < 4 && !found; di++ {
			d := sokoban.Dir(di)
			if d == canon.Dir && b.R == canon.Box.R && b.C == canon.Box.C {
				continue // the canonical push itself
			}
			wr, wc, tr, tc := b.R, b.C, b.R, b.C
			switch d {
			case sokoban.Up:
				wr, tr = b.R+1, b.R-1
			case sokoban.Down:
				wr, tr = b.R-1, b.R+1
			case sokoban.Left:
				wc, tc = b.C+1, b.C-1
			case sokoban.Right:
				wc, tc = b.C-1, b.C+1
			}
			if !onBoard(bd2, wr, wc) || bd2.Wall[wr*bd2.W+wc] || boxAt(bd2, wr, wc) {
				continue
			}
			if !onBoard(bd2, tr, tc) || bd2.Wall[tr*bd2.W+tc] || boxAt(bd2, tr, tc) {
				continue
			}
			g3 := newGame()
			g3.Move(sokoban.Up)
			g3.Move(sokoban.Up)
			if g3.Board().Player.R != wr || g3.Board().Player.C != wc {
				walk := bfsWalk(g3.Board(), wr, wc)
				if walk == "" {
					continue // push square unreachable
				}
				ok := true
				for i := 0; i < len(walk); i++ {
					ok = ok && g3.Move(wasdDir(walk[i]))
				}
				if !ok {
					continue
				}
			}
			pushes := g3.Pushes()
			if !g3.Move(d) || g3.Pushes() != pushes+1 {
				continue // not a real push
			}
			if g3.Solved() {
				continue
			}
			if _, err := Solve(g3.Board()); err != nil {
				continue
			}
			setup := "ww" + bfsWalk(g2.Board(), wr, wc) + string(wasd(d))
			wsegs, g4 := follow(g3)
			t.Logf("WRONG setup=%q wrong=%q", setup, wasd(d))
			for i, s := range wsegs {
				t.Logf("WRONG seg %d: hint=%q keys=%q", i+1, s.hint, s.keys)
			}
			t.Logf("WRONG solved=%v moves=%d pushes=%d", g4.Solved(), g4.Moves(), g4.Pushes())
			found = true
		}
	}
	if !found {
		t.Log("WRONG: none found")
	}

	// Dead end: DFS over moves (Undo-based), first state with a box on a dead
	// square or a frozen box off a goal — both unsolvable, both cheap to check.
	seen := map[string]bool{}
	var dfs func(path []sokoban.Dir, depth int) bool
	gd := newGame()
	sd := &solver{b: gd.Board()}
	sd.precompute()
	dfs = func(path []sokoban.Dir, depth int) bool {
		if depth > 12 {
			return false
		}
		k := stateKey(gd)
		if !seen[k] {
			seen[k] = true
			bd := gd.Board()
			boxes := make([]int, len(bd.Boxes))
			for i, p := range bd.Boxes {
				boxes[i] = p.R*bd.W + p.C
			}
			dead := sd.frozenOffGoal(boxes)
			for _, b := range bd.Boxes {
				if !sd.live[b.R*bd.W+b.C] {
					dead = true
				}
			}
			if dead {
				var letters strings.Builder
				for _, d := range path {
					letters.WriteString(wasd(d))
				}
				if _, err := Solve(gd.Board()); !errors.Is(err, ErrNoSolution) {
					t.Fatalf("cheap-dead state not ErrNoSolution: %v", err)
				}
				t.Logf("DEAD keys=%q moves=%d pushes=%d", letters.String(), gd.Moves(), gd.Pushes())
				return true
			}
		}
		for di := 0; di < 4; di++ {
			d := sokoban.Dir(di)
			if !gd.Move(d) {
				continue
			}
			if dfs(append(path, d), depth+1) {
				return true
			}
			gd.Undo()
		}
		return false
	}
	dfs(nil, 0)
}

func mustSolve(t *testing.T, g *sokoban.Game) []Step {
	t.Helper()
	steps, err := Solve(g.Board())
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	return steps
}

func hintLine(g *sokoban.Game, st Step) string {
	return "hint: push the box at row " + it(st.Box.R+1) + ", column " + it(st.Box.C+1) + " " + word(st.Dir)
}

// bfsWalk is the player's path from the board's player square to (tr, tc),
// avoiding walls and boxes, as WASD letters; "" when unreachable.
func bfsWalk(bd sokoban.Board, tr, tc int) string {
	start := bd.Player.R*bd.W + bd.Player.C
	target := tr*bd.W + tc
	prev := map[int]int{start: -1}
	via := map[int]byte{}
	q := []int{start}
	found := false
	for len(q) > 0 {
		cu := q[0]
		q = q[1:]
		if cu == target {
			found = true
			break
		}
		r, c := cu/bd.W, cu%bd.W
		for di, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nr >= bd.H || nc < 0 || nc >= bd.W {
				continue
			}
			n := nr*bd.W + nc
			if _, ok := prev[n]; ok || bd.Wall[n] || boxAt(bd, nr, nc) {
				continue
			}
			prev[n] = cu
			via[n] = "wsad"[di]
			q = append(q, n)
		}
	}
	if !found && start != target {
		return ""
	}
	var out []byte
	for cur := target; cur != start; cur = prev[cur] {
		out = append([]byte{via[cur]}, out...)
	}
	return string(out)
}

func boxAt(bd sokoban.Board, r, c int) bool {
	for _, b := range bd.Boxes {
		if b.R == r && b.C == c {
			return true
		}
	}
	return false
}

func onBoard(bd sokoban.Board, r, c int) bool {
	return r >= 0 && r < bd.H && c >= 0 && c < bd.W
}

func stateKey(g *sokoban.Game) string {
	b := g.Board()
	var sb strings.Builder
	sb.WriteByte(byte(b.Player.R))
	sb.WriteByte(byte(b.Player.C))
	for _, p := range b.Boxes {
		sb.WriteByte(byte(p.R))
		sb.WriteByte(byte(p.C))
	}
	return sb.String()
}

func wasd(d sokoban.Dir) string { return string("wsad"[d]) }

func wasdDir(ch byte) sokoban.Dir { return sokoban.Dir(strings.IndexByte("wsad", ch)) }

var dirWords = [4]string{"up", "down", "left", "right"}

func word(d sokoban.Dir) string { return dirWords[d] }

func it(n int) string {
	if n == 0 {
		return "0"
	}
	var out []byte
	for n > 0 {
		out = append([]byte{byte('0' + n%10)}, out...)
		n /= 10
	}
	return string(out)
}
