# ARCHITECTURE.md — qwenban

The structure below is what the code is: one Go module, single binary,
`go build -o qwenban .` at the repo root.

## Modules (files in one package each, no subcrates)
- `main.go` (package main) — CLI: parse `--level N`, `--version`, `--headless --level N --moves M`; bad flags/level → one error line + exit 1; dispatch to TUI or headless.
- `game/` — pure Sokoban logic: parse 10×10 rows, move/push rules, undo stack, restart, solved test, render rows. Never touches the terminal.
- `levels/` — the first 100 Boxoban puzzles via `go:embed` of `data/000.txt` (Apache-2.0 LICENSE shipped beside it); index 0 = level 1.
- `tui/` — level list and play screen: raw mode + keys (arrows/WASD, u/r/Esc/q, Enter), alternate screen, redraw on resize, restore terminal on exit.

## Interfaces
```go
package game
type State struct { /* rows, player, boxes, goals, moves, pushes, history */ }
func NewState(rows []string) (State, error)   // error if not 10x10/one player/4 boxes+goals
func (s *State) Move(d Dir) bool              // false = blocked; no state/counters change
func (s *State) Undo() bool                   // false = nothing to undo; restores prior board + counters
func (s *State) Reset()                       // restart level
func (s State) Solved() bool                  // every box on a goal
func (s State) Render() []string              // rows: # @ + $ * . space
type Dir int                                  // Up Down Left Right
func ParseMoves(s string) ([]Dir, error)      // l/u/r/d both cases; error on junk

package levels
func All() [][]string                         // 100 levels, each 10 rows

package tui
func Run(startLevel int) error                // 0 = open list; restores terminal before return

// main: func runHeadless(level int, moves string) error  // prints board + "solved"/"not solved"
```

## Dependencies
main → {game, levels, tui}; tui → {game, levels}; game and levels depend on nothing. Core (game) never depends on tui or main.

## Tests, checks, reference data
- `game/*_test.go` — push/undo/solved rules on hand-made boards; `levels/*_test.go` — level N rows equal 000.txt puzzle N-1 (embedded, offline).
- Reference data: `data/000.txt` + `data/LICENSE` (pinned Boxoban commit, REFERENCES.md), embedded via `//go:embed`.
- Checks: `./verify.sh` (gofmt/vet/test/build, root); CI `.github/workflows/ci.yml`; acceptance checks in CHECKS.md / plan items, incl. headless via the binary and TUI via `openloop play`.