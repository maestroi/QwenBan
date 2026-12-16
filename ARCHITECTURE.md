# Architecture — qwenban

No code exists yet (docs + verify.sh only); this is the planned structure. One Go module, one `main` package at the repo root (GOAL mandates `go build -o qwenban .`); split by files, not packages, so rules stay testable without a terminal.

## Files and jobs
- `main.go` — flags (`--level`, `--version`, `--headless`), one-line errors + exit 1, picks UI or headless; no game rules.
- `game.go` — pure Sokoban rules: move, push, undo, restart, solved; no terminal code.
- `levels.go` — the 100 Boxoban puzzles embedded via `//go:embed levels/levels.txt`; parsing to boards.
- `ui.go` — terminal: raw mode (`golang.org/x/term`), alternate screen, level list, board + status line, key handling, resize redraw.
- `headless.go` — plays `l u r d` letters (upper = push) on a level, prints final board + `solved`/`not solved`.

## Interfaces between files
```go
type Game struct{ Rows []string; Moves, Pushes int; history []string }
func NewGame(rows []string) *Game
func (g *Game) Move(dir [2]int) (pushed bool, moved bool) // blocked = false,false
func (g *Game) Undo() bool; func (g *Game) Restart()
func (g *Game) Solved() bool

func LevelRows(n int) ([]string, error) // n in 1..100, from embedded levels/levels.txt
func RunHeadless(level int, moves string) error
func RunUI() error
```

## Dependencies
`ui.go`, `headless.go`, `main.go` → `game.go` and `levels.go`; `game.go` and `levels.go` depend on nothing. Rules never depend on the frontend; `ui.go` is the only file importing `golang.org/x/term`.

## Tests, checks, reference data
- `game_test.go`, `levels_test.go` next to code (stdlib `testing`): push/undo/solved rules; levels 1–100 equal Boxoban puzzles 0–99.
- `levels/levels.txt` — first 100 puzzles of the pinned `000.txt` (REFERENCES.md) + `levels/LICENSE` (Apache-2.0), fetched once and committed.
- `verify.sh` gates gofmt/vet/build/test; acceptance checks (headless outcomes, level compare, TUI via `openloop play`) live in the plan items, not verify.sh.
