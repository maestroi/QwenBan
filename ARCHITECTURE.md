# ARCHITECTURE — qwenban (Go Sokoban)

Implemented as planned: one module (`go.mod` at root, stdlib + golang.org/x/term), six packages.

## Packages, one job each
- `internal/game` — pure Sokoban state: load board, move/push rules, undo, solve check, move/push counters, render in standard chars. No I/O.
- `internal/levels` — the 100 built-in levels: `go:embed` of generated `levels.txt` (first 100 Boxoban puzzles) + Apache-2.0 `LICENSE`; serve level N.
- `internal/solve` — the program's own solver: push-based A* over box configurations (player normalized to its reachable region), dead-square prune from reverse pull-BFS per goal, heuristic = Hungarian min-cost box→goal push-distance matching; returns the solution letters and the first push (for hints). No I/O, stdlib only.
- `internal/xsb` — standard Sokoban level files (`.xsb`/`.sok`/`.txt`): a level is a maximal run of board-row lines (`# @ + $ * .` + space); blank lines and other lines (titles, `; N`) separate; rows padded to the widest; `Validate` checks play-requirements (player present, closed by walls via flood fill, boxes == goals).
- `internal/progress` — best moves per level source in `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`), one JSON file per source key (sha256-named); best effort: an unreachable dir means no marks, never a crash.
- `main` (repo root) — CLI (`solve FILE`, `play FILE`, `--level`, `--file` + `--headless`, `--version`, `--help`/`-h`), TUI (alt screen, raw mode, list + play, redraw in place, resize redraw, `h` hint, progress marks), headless runner. Only package touching the terminal.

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
func (b Board) Pos() Pos // static layout + player square, for solving/hints
// internal/solve
type Push struct{ Row, Col int; Dir game.Dir } // box square before the push, 0-based
type Result struct{ Moves string; FirstPush *Push }
func SolveBoard(p game.Pos) (Result, bool) // false: no solution (search exhausted)
// internal/xsb
type Level struct{ Rows []string }
func Parse(path string) ([]Level, error)
func Validate(path string, n int, l Level) error // play-requirements, names file+level
// internal/progress
func Open(key string) *Store // key: "builtin" or an absolute file path
func (s *Store) Best(level int) (int, bool)
func (s *Store) Record(level, moves int)
func (s *Store) Save() error
// internal/levels
func Get(n int) (rows []string, err error) // n in 1..100
```

The TUI plays any source through a small `source` interface (Title/Count/Rows/Key): the built-in 100 and one file. The hint (`h`) solves the current position and marks `Result.FirstPush` on the board; the status line carries the hint or the no-solution message.

## Dependencies
main → internal/game, internal/levels, internal/solve, internal/xsb, internal/progress; solve/xsb/progress → game at most (solve needs `game.Pos`/`game.Dir`, xsb needs `game.Load` for validation); game depends on stdlib alone; levels only embeds. Core never imports x/term or main.

## Tests, checks, reference data
- `go test` files beside code: `internal/game/game_test.go` (rules, undo, counters, render, Pos), `internal/levels/levels_test.go` (100 levels, puzzle-0 rows), `internal/solve/solve_test.go` (Wiki example, dead level, already solved, box count, level-1 replay, mid-state hint), `internal/xsb/xsb_test.go` (parsing, padding, separators, validation errors), `internal/progress/progress_test.go` (best-kept, round trip, data dir), and at the root `main_test.go` (headless CLI), `cmd_test.go` (solve/play subcommands, bad files, --file headless), `help_test.go`, `listpos_test.go`, `tui_test.go`, `hint_test.go` (hint flow, progress marks), `openvalidate_test.go` (`solve` and `--headless --file` reject a level not closed by walls: one-line error, exit 1, empty stdout) and `laterlevel_test.go` (an invalid later level of a file is reported with its one-line error, not skipped). Headless-only, no pty.
- Gate `./verify.sh`; CI `.github/workflows/ci.yml` on push and PR (runs `./verify.sh`, headless level checks, then the solver on the first two puzzles of each Boxoban set — solve + replay must end `solved`; Go build cached via setup-go); release `.github/workflows/release.yml` on `v*` tags (tag must match the version in `main.go`; builds linux amd64, publishes a GitHub Release with the CHANGELOG section as notes). Milestone proofs `checks/m1..m6.sh` and `checks/s-m1..s-m6.sh`, listed in CHECKS.md.
- Reference data: `internal/levels/levels.txt` + `internal/levels/LICENSE` — generated once from the pinned REFERENCES.md URL, then committed; binary never committed.
