# ARCHITECTURE.md — qwenban

The structure below is what the code is: one Go module, single binary,
`go build -o qwenban .` at the repo root.

## Modules (files in one package each, no subcrates)
- `main.go` (package main) — CLI: subcommands `solve FILE` (first level, one line of letters, `no solution` + exit 1) and `play FILE [--level N]`; flags `--level N`, `--version`, `--headless --level N --moves M`, additive `--file F` for headless replay on file levels; bad flags/level/file → one error line + exit 1; dispatch to TUI or headless.
- `game/` — pure Sokoban logic: parse rows, move/push rules, undo stack, restart, solved test, render rows; `View` exposes walls/goals/sorted boxes/player as solver input. Never touches the terminal.
- `levels/` — the first 100 Boxoban puzzles via `go:embed` of `data/000.txt` (Apache-2.0 LICENSE shipped beside it); index 0 = level 1. `file.go` parses standard level files (`.xsb`/`.sok`/`.txt`, Boxoban `; N` included): board rows split levels, pad to a rectangle, validate player/box-goal counts/closed by walls.
- `solver/` — the program's own A* over box placements: player normalized to its reachable region, min-cost box-to-goal matching (Hungarian over box-free BFS distances), corner dead cells + recursive freeze deadlocks, hand-rolled heap; steps replay through `game.State`. Standard library only.
- `progress/` — best result per level source in one JSON file under `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`); best effort (broken/missing store starts empty).
- `tui/` — level list and play screen: raw mode + keys (arrows/WASD, `h` hint, u/r/Esc/q, Enter), alternate screen, redraw on resize, restore terminal on exit; plays a `Source` (built-ins or a file) and marks solved levels from the store.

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
func ParseFile(path string) ([][]string, error)  // standard level file

package solver
type Step struct { Dir game.Dir; Push bool; Box int }
func NewBoard(rows []string) (game.View, error)
func Solve(v game.View) ([]Step, bool)        // false = exhausted, no solution
func Letters(steps []Step) string             // l u r d, upper = push

package progress
func Key(path string) string                  // "builtin" or absolute path
func Open() *Store
func (s *Store) Best(key string, level int) (Best, bool)
func (s *Store) Record(key string, level, moves, pushes int)  // fewest wins

package tui
type Source struct { Title string; Levels [][]string; Key string }
func Run(src Source, startLevel int) error   // 0 = open list; restores terminal before return

// main: runSolve / runPlay / runHeadless(rows, moves)  // solve prints one
// line; headless prints board + "solved"/"not solved"; errNoSolution → "no solution" exit 1
```

## Dependencies
main → {game, levels, progress, solver, tui}; tui → {game, progress, solver}; solver → game; progress, game and levels depend on nothing. Core (game) never depends on tui, solver or main.

## Tests, checks, reference data
- `game/*_test.go` — push/undo/solved rules on hand-made boards; `levels/*_test.go` — level N rows equal 000.txt puzzle N-1 (embedded, offline).
- Reference data: `data/000.txt` + `data/LICENSE` (pinned Boxoban commit, REFERENCES.md), embedded via `//go:embed`.
- Checks: `./verify.sh` (gofmt/vet/test/build, root); CI `.github/workflows/ci.yml`; acceptance checks in CHECKS.md / plan items, incl. headless via the binary and TUI via `openloop play`.