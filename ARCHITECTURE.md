# ARCHITECTURE — qwenban

## Modules — one Go module `qwenban`, built with `go build -o qwenban .` at the repo root
- `main.go` (package main): CLI — commands (`solve FILE`, `play FILE`) and flags (`--level`, `--version`, `--headless --moves`, `--file` for headless replays on file levels), one-line errors + exit 1, dispatch headless vs TUI.
- `game/`: pure Sokoban rules — level parsing (`ParseLevel`), state, moves/pushes, undo, counters, solved test, board accessors (`IsWall`, `IsGoal`, `Player`, `Boxes`, `BoxCount`, `GoalCount`, `Closed`); no terminal I/O.
- `levels/`: built-in data — embeds Boxoban `000.txt` puzzles 0–99 + Apache-2.0 LICENSE; serves levels per number.
- `sokfile/`: standard Sokoban level files (`.xsb`/`.sok`/`.txt`) — `Parse` (all levels) and `ParseFirst` (the first level, for `solve`); classifies board rows, pads ragged rows, validates closed-by-walls and box/goal counts, names the offending level in errors.
- `solver/`: the program's own search — A* over push-states (sorted box cells + the player's reachable region), minimum-cost bipartite matching (Hungarian) heuristic over per-goal BFS distances, dead-square and freeze-deadlock pruning, push replay into `l u r d` letters; `Solve`, `SolveFrom` and `FirstPush` (the hint).
- `progress/`: best results per level source — JSON under `$XDG_DATA_HOME/qwenban` (default `~/.local/share/qwenban`), one file per source (built-in key `boxoban000`; file key = sanitised base name + sha256 of the absolute path), atomic save.
- `tui/`: terminal UI — level list (with solved marks), in-place board + status drawing (alternate screen, raw keys, resize redraw), hint key; drives game, solver and progress.

## Interfaces between them
```go
package game
type Dir int // Left/Up/Right/Down (via DirFromLetter)
func ParseLevel(text string) (Level, error)
func NewState(l Level) *State
func (s *State) Move(d Dir) bool // blocked move = no-op, returns false
func (s *State) Undo(); func (s *State) Rows() []string
func (s *State) Solved() bool; func (s *State) Moves() int; func (s *State) Pushes() int
func (l Level) IsWall(i int) bool; func (l Level) IsGoal(i int) bool
func (l Level) Player() int; func (l Level) Boxes() []int
func (l Level) BoxCount() int; func (l Level) GoalCount() int; func (l Level) Closed() bool

package levels
const Count = 100
func Get(n int) (Level, error) // n is 1..Count

package sokfile
func Parse(text string) ([]game.Level, error)      // every level, validated
func ParseFirst(text string) (game.Level, error)   // the first level only

package solver
func Solve(l game.Level) (string, bool)                          // one line of moves
func SolveFrom(l game.Level, boxes []int, player int) (string, bool)
func FirstPush(l game.Level, boxes []int, player int) (int, game.Dir, bool)

package progress
type Best struct{ Moves, Pushes int }
func Open(key string) (*Store, error) // under $XDG_DATA_HOME/qwenban
func KeyForFile(path string) (string, error)
func (s *Store) Best(n int) (Best, bool); func (s *Store) Record(n int, b Best) bool
func (s *Store) Save() error

package tui
func Run(startLevel int) error // 0 = open list; returns after quit
func RunFile(lvs []game.Level, title string, prog *progress.Store, startLevel int) error
```

## Dependencies — main → {game, levels, sokfile, solver, progress, tui}; tui → {game, levels, solver, progress}; solver/sokfile/progress → game (levels only); game → stdlib only. Core logic never imports the TUI; the only third-party dependency is golang.org/x/term (raw terminal mode).

## Tests, checks, reference data — unit tests beside the code (`game/`, `levels/`, `sokfile/`, `solver/`, `progress/`; `go test ./...`, the hard-set timing behind `QB_BENCH=1`); acceptance checks `checks/m1.sh`…`m8.sh` (goal 1) and `checks/g2m1.sh`…`g2m8.sh` (goal 2), repo gate `./verify.sh`, CI `.github/workflows/ci.yml` (incl. solver outcomes on `testdata/` fixtures); data `levels/boxoban000.txt` + `levels/LICENSE` (pinned commit 78011d8 per REFERENCES.md) and `testdata/unfiltered-p0..9.xsb` / `testdata/hard-p0..9.xsb` (first ten puzzles of each set, same pin).
