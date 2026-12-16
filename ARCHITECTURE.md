# ARCHITECTURE — qwenban
Repo is brand-new: no .go files or go.mod yet; first increment runs `go mod init qwenban`.
One module, root main + three packages.

- `main.go` (package main) — CLI: `--level`, `--headless --moves`, `--version`; bad input = one error line + exit 1; headless playback: apply moves, print `Rows()`, final line `solved`/`not solved`.
- `internal/sokoban` — pure engine: level parse, move/push rules, blocked-move = no-op, undo (push undoes with box), restart, solved, board render. Stdlib only, no I/O.
- `internal/levels` — the 100 built-in puzzles (go:embed), `testdata/000.txt` (pinned Boxoban copy, offline fidelity test), LICENSE (Apache-2.0) shipped beside.
- `internal/tui` — terminal only: raw mode + alternate screen via x/term, level list, board + status line, keys, resize redraw; drives sokoban.

Dependencies: main → sokoban, levels, tui; tui → sokoban, levels; sokoban and levels depend on nothing. Core never depends on a frontend.
```go
// internal/sokoban
type Dir int; const (Up Dir = iota; Down; Left; Right)
type Game struct{ /* grid, player, boxes, moves, pushes, history */ }
func NewLevel(rows string) (*Game, error)
func (g *Game) Move(d Dir) bool // false = blocked, counts no move
func (g *Game) Undo() bool
func (g *Game) Restart()
func (g *Game) Solved() bool
func (g *Game) Moves() int
func (g *Game) Pushes() int
func (g *Game) Rows() []string // chars: # @ + $ * . space
// internal/levels
func All() []string // All()[0] = level 1 … All()[99] = level 100
// internal/tui
func Run(startLevel int) error // nil = quit cleanly, terminal restored
// main.go
func parseMoves(s string) ([]sokoban.Dir, error) // l u r d any case; bad letter → error
```

Tests: sokoban_test.go (push/block/undo/solved/render); levels_test.go (all 100 vs testdata/000.txt row for row). Checks: ./verify.sh (gofmt, vet, build, test) + CI (.github/workflows/ci.yml: same + headless on a few levels). Release: v* tag → linux amd64 + GitHub Release; --version prints the tag's version.