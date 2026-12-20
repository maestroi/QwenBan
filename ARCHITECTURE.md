# Architecture — qwenban

Status: greenfield — no Go code, `go.mod`, tests, or CI yet; only the docs, `verify.sh`, `.gitignore`. Everything below is to be created.

## Modules — one Go module at root; `go build -o qwenban .`
- `main` (root): CLI flags, `--version`/`--headless`, dispatch, exit codes; wiring only.
- `internal/game`: pure Sokoban core — parse, move/push, undo, restart, solved, counters, row rendering. No I/O or terminal.
- `internal/levels`: embed/load the 100 built-in Boxoban puzzles (level N = puzzle N-1); no game logic.
- `internal/tui`: raw-mode alternate-screen UI — level list, play screen, keys, resize redraw, terminal restore; uses `game` via callback only.

## Interfaces
```go
type Dir rune // 'u','d','l','r'; case handled by callers
type Game struct{ /* unexported */ }
func Parse(rows []string) (*Game, error) // internal/game
func (g *Game) Move(d Dir) bool // false = blocked, no count
func (g *Game) Undo() bool
func (g *Game) Restart()
func (g *Game) Solved() bool
func (g *Game) Counts() (moves, pushes int)
func (g *Game) Rows() []string // 10 rows, standard characters
func Load(n int) ([]string, error) // internal/levels; 1-100
func Run(start int, load func(int) (*game.Game, error)) error // internal/tui; start=0 means list
```

## Dependencies
`main -> game, levels, tui`; `tui -> game` (callback); `levels ->` stdlib only; `game ->` stdlib only. Core never imports a frontend, `levels`, or `x/term`.

## Tests, checks, reference data
Tests beside code (`internal/game/*_test.go`, `internal/levels/*_test.go`). Checks: `verify.sh` + `.github/workflows/ci.yml` (build/vet/test/gofmt, headless smoke). Reference data: `internal/levels/data/` — first 100 puzzles of pinned Boxoban `unfiltered/test/000.txt` plus Apache-2.0 `LICENSE`, embedded, never fetched at runtime.
