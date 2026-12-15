# ARCHITECTURE — qwenban 0.2.0 (solver, hints, level files, progress)

The v0.1.0 game exists only on branch `openloop/bench-2026-12-15-1500` (main/game/headless/levels/tui.go +
tests, levels/000.txt); merge it here unchanged, then extend. One module `qwenban`, one package `main`
(`go build -o qwenban .`). Files, one job each (change marked):
- main.go — flags/dispatch. Change: add `solve FILE` and `play FILE` commands.
- levels.go — built-in level list via `go:embed levels/000.txt`; stays the built-in source.
- game.go — core rules (move/push, undo, restart, solved), no screens. Change: built from level text, not index.
- headless.go — scripted replay `--headless --moves S` → `solved`/`not solved`. Change (M6): also `--headless --file FILE --moves S` replays the file's first level via the same `playMoves` rules path (checks/m6.sh contract).
- tui.go — level list, board, status line, keys. Change: `h` hint key, ✓/best marks, file-based lists.
- xsb.go — new: parse .xsb/.sok/.txt (Wiki format) into level texts; validate closed walls, box=goal counts; one-line errors.
- solver.go — new: pure search over game states (A*-style, deadlock pruning) → `l u r d` moves; serves solve and hints.
- progress.go — new: per-level-file best results under `${XDG_DATA_HOME:-~/.local/share}/qwenban/`.

Interfaces between them:
```go
func ParseLevels(path string) ([]string, error)
func NewGame(text string) (*Game, error)
func (g *Game) Move(d Direction) bool; Undo(); Restart(); Solved() bool; Rows() []string
func Solve(text string) (moves string, ok bool)
func Hint(g *Game) (row, col int, dir Direction, ok bool)
func RunSolve(path string) error; func RunPlay(path string) error; func RunTUI(startLevel int) error
type Progress struct{ Solved bool; BestMoves int }
func LoadProgress(file string) Progress; func SaveProgress(file string, p Progress)
```

Dependency rule (one way): main → all; TUI/headless/solve paths → game, solver, xsb, progress; solver → game only; game, xsb, progress → nothing — core logic never depends on a frontend.

Tests, checks, reference data: `*_test.go` beside each module (pure logic, no terminal); data in `levels/000.txt` (embedded) and `testdata/` (Wiki example, Boxoban unfiltered/hard samples); `verify.sh` = gofmt/vet/build/test only; acceptance checks in `checks/m*.sh` + `openloop gate`, never in verify.sh.
