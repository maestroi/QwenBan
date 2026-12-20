# Architecture — qwenban
Greenfield (no Go code yet). Go module at the repo root, root package `main` (`go build -o qwenban .`); stdlib + `golang.org/x/term` only.

## Packages and their one job
- `main` (root `*.go`): CLI flags, headless run and printing, wiring; `version = "0.1.0"` (override `-ldflags -X main.version`).
- `internal/game`: pure Sokoban rules and state — move/push, undo, restart, solved test, counters, board characters; no I/O.
- `internal/levels`: embedded Boxoban data (`000.txt`, `LICENSE` via `//go:embed`) parsed into levels 1–100; nothing else.
- `internal/tui`: terminal only — alternate screen, raw mode, keys, list/play screens, resize redraw, quit restore.

## Interfaces
```go
package levels
type Level [10]string  // 10 rows of 10 standard characters
func Get(n int) (Level, error)  // n = 1..100, else error
func Parse(text string) ([]Level, error)  // `; N`-headed puzzles
package game
func New(l levels.Level) *State
func (s *State) Move(letter byte) (changed bool, err error)  // l u r d any case; err other
func (s *State) Undo() bool; func (s *State) Restart()
func (s *State) Solved() bool; func (s *State) Rows() [10]string; func (s *State) Stats() (moves, pushes int)
package tui
func Run(start int, in, out *os.File) error  // 0 = list, 1..100 = play
```

## Dependencies: `main` → `tui`, `game`, `levels`; `tui` → `game`, `levels`; `game` → `levels`; `levels` → stdlib. Core `game` never imports `tui` or `main`.

## Tests, checks, reference data
- Unit tests (no TTY, run by `verify.sh`): `internal/game/game_test.go`, `internal/levels/levels_test.go`, `internal/tui` keys, root `main_test.go` (headless output/exit codes).
- Reference data: `internal/levels/000.txt` (puzzles 0–99 verbatim) and `internal/levels/LICENSE` (Apache-2.0); `scripts/check_levels.sh` diffs all 100 headless boards against the pinned download.
- CI/acceptance: `.github/workflows/ci.yml` (gofmt/build/vet/test) and tag release workflow; TTY checks (list, play, resize, restore) run through `openloop play`, not `verify.sh`.
