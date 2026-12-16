# Architecture — qwenban (Go Sokoban TUI)

One Go module `qwenban`, package `main` at the repo root (GOAL pins `go build -o qwenban .`).
The version lives in `main.go` (`const version = "0.1.0"`); the release workflow checks a
pushed `v*` tag's `--version` against it. Files (no packages below root; one job each):

- `main.go` — CLI: parse `--level N`, `--version`, `--headless --moves`; exit 1 + one line on bad input.
- `game.go` — core rules: board state, moves/pushes, undo/restart, solved check. No I/O, no TTY.
- `levels.go` — `//go:embed levels.txt`; parse `; N` puzzles; `Level(n)` returns the parsed board.
- `headless.go` — apply move letters to a game, print board + `solved`/`not solved`.
- `tui.go` — list screen (levels 1-100 on a 10x10 grid, selection moves with arrows/WASD), play screen, key loop, alt-screen + raw mode (golang.org/x/term), redraw on resize (SIGWINCH).
- `levels.txt` — puzzles 0–99 of Boxoban 000.txt, one `; N` block each; `LICENSE.txt` beside it (Apache-2.0).

Interfaces between them:

```go
type Board struct { w, h int; grid []byte; goals []bool; boxes [][2]int; px, py int }
func Parse(rows []string) (Board, error)    // one puzzle's 10 rows
func (b Board) Render() []string            // standard chars, one string per row
type Game struct { b, start Board; moves, pushes int; hist []histEntry }
func NewGame(b Board) *Game
func (g *Game) Board() Board; func (g *Game) Moves() int; func (g *Game) Pushes() int
func (g *Game) CanUndo() bool
func (g *Game) Move(dx, dy int) bool        // false = blocked, counts nothing
func (g *Game) Undo(); func (g *Game) Restart(); func (g *Game) Solved() bool
func Level(n int) (Board, error)            // levels.go: level N is puzzle N-1
```

Dependencies: `main`, `headless`, `tui` depend on `game` and `levels`; `game` and `levels` depend on
nothing else. Core logic (`game.go`, `levels.go`) never touches the terminal or flags.

Tests/checks: `game_test.go`, `levels_test.go` at the root (stdlib `testing`); `levels_test` fetches the
pinned 000.txt and diffs all 100 levels against the embedded copy. `verify.sh` = build + vet + test + gofmt.
TUI checked via `openloop play`, logic via `--headless`. CI/release per GOAL.md ("Done means").
