# Architecture — qwenban (Go Sokoban TUI, green field: no code exists yet)

One Go module `qwenban`, package `main` at the repo root (GOAL pins `go build -o qwenban .`).
Files (no packages below root; one job each):

- `main.go` — CLI: parse `--level N`, `--version`, `--headless --moves`; exit 1 + one line on bad input.
- `game.go` — core rules: board state, moves/pushes, undo/restart, solved check. No I/O, no TTY.
- `levels.go` — `//go:embed levels.txt`; parse `; N` puzzles; `Level(n)` returns the parsed board.
- `headless.go` — apply move letters to a game, print board + `solved`/`not solved`.
- `tui.go` — list screen (levels 1-100 on a 10x10 grid, selection moves with arrows/WASD), play screen, key loop, alt-screen + raw mode (golang.org/x/term), redraw on resize (SIGWINCH).
- `levels.txt` — puzzles 0–99 of Boxoban 000.txt, one `; N` block each; `LICENSE.txt` beside it (Apache-2.0).

Interfaces between them:

```go
type Cell byte; type Board struct{ w, h int; g [][]Cell; boxes, goals, px, py ... }
func Parse(s string) (Board, error)          // one puzzle's 10 rows
type Game struct { b Board; moves, pushes int; hist []Game }
func NewGame(b Board) *Game
func (g *Game) Move(dx, dy int) bool         // false = blocked, counts nothing
func (g *Game) Undo(); func (g *Game) Restart(); func (g *Game) Solved() bool
func Render(b Board) []string               // standard chars, one string per row
```

Dependencies: `main`, `headless`, `tui` depend on `game` and `levels`; `game` and `levels` depend on
nothing else. Core logic (`game.go`, `levels.go`) never touches the terminal or flags.

Tests/checks: `game_test.go`, `levels_test.go` at the root (stdlib `testing`); `levels_test` fetches the
pinned 000.txt and diffs all 100 levels against the embedded copy. `verify.sh` = build + vet + test + gofmt.
TUI checked via `openloop play`, logic via `--headless`. CI/release per GOAL.md ("Done means").
