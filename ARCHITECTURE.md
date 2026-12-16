# ARCHITECTURE — qwenban (Go Sokoban)

Implemented as planned: one module (`go.mod` at root, stdlib + golang.org/x/term), three packages.

## Packages, one job each
- `internal/game` — pure Sokoban state: load board, move/push rules, undo, solve check, move/push counters, render in standard chars. No I/O.
- `internal/levels` — the 100 built-in levels: `go:embed` of generated `levels.txt` (first 100 Boxoban puzzles) + Apache-2.0 `LICENSE`; serve level N.
- `main` (repo root) — CLI (`--level`, `--version`, `--headless`), TUI (alt screen, raw mode, list + play, resize redraw), headless runner. Only package touching the terminal.

## Interfaces between them
```go
// internal/game
type Board struct{ /* walls, goals, boxes, player, undo stack */ }
func Load(rows []string) (Board, error)
func (b *Board) Move(dir Dir) (moved, pushed bool) // illegal move: no-op
func (b *Board) Undo() bool
func (b Board) Solved() bool
func (b Board) Counters() (moves, pushes int)
func (b Board) Render() []string
// internal/levels
func Get(n int) (rows []string, err error) // n in 1..100
```

## Dependencies
main → internal/game and internal/levels only; game depends on stdlib alone; levels only embeds. Core never imports x/term or main.

## Tests, checks, reference data
- `go test` files beside code: `internal/game/game_test.go` (rules, undo, counters, render), `internal/levels/levels_test.go` (100 levels, puzzle-0 rows), `main_test.go` at the root (headless CLI: moves parsing, blocked moves, exit codes). Headless-only, no pty.
- Gate `./verify.sh`; CI `.github/workflows/ci.yml` (build, vet, test, `gofmt -l`, headless checks); release `.github/workflows/release.yml` on `v*` tags. Milestone proofs `checks/m1..m6.sh`, listed in CHECKS.md.
- Reference data: `internal/levels/levels.txt` + `internal/levels/LICENSE` — generated once from the pinned REFERENCES.md URL, then committed; binary never committed.
