# ARCHITECTURE — qwenban (Go Sokoban)

Implemented as planned: one module (`go.mod` at root, stdlib + golang.org/x/term), three packages.

## Packages, one job each
- `internal/game` — pure Sokoban state: load board, move/push rules, undo, solve check, move/push counters, render in standard chars. No I/O.
- `internal/levels` — the 100 built-in levels: `go:embed` of generated `levels.txt` (first 100 Boxoban puzzles) + Apache-2.0 `LICENSE`; serve level N.
- `main` (repo root) — CLI (`--level`, `--version`, `--help`/`-h`, `--headless` + `--moves`), TUI (alt screen, raw mode, list + play, redraw in place, resize redraw), headless runner. Only package touching the terminal.

## Interfaces between them
```go
// internal/game
type Board struct{ /* walls, goals, boxes, player, undo stack */ }
func Load(rows []string) (*Board, error)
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
- `go test` files beside code: `internal/game/game_test.go` (rules, undo, counters, render), `internal/levels/levels_test.go` (100 levels, puzzle-0 rows), and at the root `main_test.go` (headless CLI: moves parsing, blocked moves, exit codes), `help_test.go` (`--help`/`-h` usage, exit 0), `listpos_test.go` (list position header), `tui_test.go` (redraw in place: one full-screen clear on entry). Headless-only, no pty.
- Gate `./verify.sh`; CI `.github/workflows/ci.yml` on push and PR (runs `./verify.sh` — gofmt, vet, build, test — then headless level checks; Go build cached via setup-go); release `.github/workflows/release.yml` on `v*` tags (tag must match the version in `main.go`; builds linux amd64, publishes a GitHub Release with the CHANGELOG section as notes). Milestone proofs `checks/m1..m6.sh`, listed in CHECKS.md.
- Reference data: `internal/levels/levels.txt` + `internal/levels/LICENSE` — generated once from the pinned REFERENCES.md URL, then committed; binary never committed.
