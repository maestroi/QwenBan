# ARCHITECTURE — qwenban (stdlib + golang.org/x/term; as built)
## Packages
- `.` (main.go): flags (`--level --headless --moves --file --version`), `solve`/`play` subcommands, alternate-screen UI, level list (built-in and per file, with progress marks), key loop, redraw, terminal save/restore. Job: drive and draw.
- `internal/game`: pure Sokoban rules — move/push/undo/restart, solved check, counters, board render (`# @ + $ * .`), and a `Board` snapshot for the solver. No I/O, fully testable.
- `internal/levels`: go:embed `boxoban.txt` (level N = puzzle N-1) plus `file.go`: parse standard level files (`.xsb`/`.sok`/`.txt`, several levels, `;` comments and `; N` headers, validation: one player, boxes == goals, ≤64×64, wall-closed). Ships `LICENSE` (Apache-2.0); pinned copies in `testdata/000.txt` and `testdata/hard000.txt`.
- `internal/solver`: the program's own A* over box pushes — dead-square pruning (reverse push-graph flood from the goals), player-reach canonicalisation, min-cost box-to-goal matching (Hungarian) as heuristic; returns pushes plus the full move letters; `ErrNoSolution` only after the search is exhausted.
- `internal/progress`: per-set JSON store in `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`): best moves per level.

## Interfaces
```go
// main
func parseFlags(args []string) (options, error) // --level --headless --moves --file --version
func runSubcommand(sub string, o options) error // solve, play
// internal/levels
func Level(n int) ([]string, error)             // built-in; 1-based; error outside 1..100
func ParseFile(path string) ([][]string, error) // standard file; errors name file and level
// internal/game
type State struct{ ... }
func New(level []string) *State
func (s *State) Move(dir Dir) bool    // false = blocked, counts no move
func (s *State) Undo() bool
func (s *State) Restart()
func (s *State) Solved() bool
func (s *State) Moves() int
func (s *State) Pushes() int
func (s *State) Render() []string
func (s *State) Board() Board
// internal/solver
func Solve(b game.Board) ([]Push, string, error) // ErrNoSolution = "no solution"
// internal/progress
func Dir() string
func Load(dir string) *Store
func (s *Store) Best(set string) map[int]int
func (s *Store) Record(set string, level, moves int)
func (s *Store) Save()
```

## Dependencies
main → game, levels, solver, progress; solver → game; game and progress depend on nothing (progress on the stdlib's JSON and `os`); never the reverse.

## Tests, checks, reference data
- Tests beside code: `game_test.go` (rules/undo/blocked), `levels_test.go` (diff vs pinned file), `file_test.go` (parser/validation), `solver_test.go`, `progress_test.go`, `main_test.go` (flags, headless), `main_solve_test.go` (subcommands, `--file` replay), `ui_flicker_test.go` (redraw in place); reference data: `testdata/000.txt` (built-in levels, pinned fetch), `testdata/hard000.txt` (pinned hard puzzles, for offline checks and CI).
- Gate: `verify.sh` (gofmt, vet, build, test); CI also runs the headless outcome and the solver outcome over puzzles of both sets.