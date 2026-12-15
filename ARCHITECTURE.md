# ARCHITECTURE — qwenban

Repo state: one Go module `qwenban` at the root — main.go/levels.go/game.go/headless.go/tui.go plus levels/000.txt (pinned Boxoban, Apache-2.0) and their tests; tui.go landed with M4. Structure below is the agreed module boundary.

One Go module `qwenban`, one package `main` at the repo root (GOAL: `go build -o qwenban .`). Files, one job each:
- `main.go` — flags (`--level N`, `--version`, `--headless --moves S`), no args → level list `RunTUI(0)`, valid `--level N` → `RunTUI(N)`, one-line errors + exit 1, dispatch.
- `levels.go` — 100 levels via `go:embed levels/000.txt` (puzzles 0–99; Apache-2.0 LICENSE beside it); parse `; N` headers.
- `game.go` — core rules: move/push, blocked moves, undo stack, restart, solved check, moves/pushes counters. Knows nothing of screens.
- `headless.go` — parse `l u r d` (either case, caps = push), drive Game, print board then `solved`/`not solved`.
- `tui.go` — alternate screen: level list, board + status line, arrows/WASD/enter/u/r keys, resize redraw, exact terminal restore.

Interfaces between them:
```go
type Game struct{ Level, Moves, Pushes int; /* board, undo stack */ }
func NewGame(level int) (*Game, error)      // 1..100, else one-line error
func (g *Game) Move(d Direction) bool       // false = blocked, no counters
func (g *Game) Undo(); func (g *Game) Restart(); func (g *Game) Solved() bool
func (g *Game) Rows() []string              // board rows: # @ + $ * . space
func Level(n int) (string, error)           // level text, 1..100
func RunHeadless(n int, moves string) error
func RunTUI(startLevel int) error           // startLevel 0 = open the list
```

Dependency rule (one way): main → all; headless, tui → game + levels; game → nothing; levels → embedded file. No frontend inside game logic.

Tests/checks/reference data: `game_test.go`, `levels_test.go` (embedded vs pinned file), `main_test.go` (flags); pinned 000.txt excerpt in `testdata/` for the M3 diff; `verify.sh` (gofmt/vet/build/test, exists) + `.github/workflows/ci.yml` (same + headless on a few levels); acceptance checks live in CHECKS.md / `openloop gate`, never in verify.sh.
