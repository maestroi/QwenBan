# ARCHITECTURE — qwenban
One Go module (`go.mod`, go 1.27): root main + six packages; stdlib + golang.org/x/term.

- `main.go` (package main) — CLI in two forms: built-in (`--level N`, `--headless --moves`,
  `--version`) and file (`solve FILE`, `play FILE`, each taking the same flags); version
  stamped at release build with `-ldflags "-X main.version=…"` (prints `dev` otherwise);
  bad input = one error line + exit 1; headless playback: apply moves, print `Rows()`,
  final line `solved`/`not solved`.
- `internal/sokoban` — pure engine: level parse, move/push rules, blocked-move = no-op,
  undo (push undoes with box), restart, solved, board render, `Board()` snapshot for the
  solver. Stdlib only, no I/O.
- `internal/levels` — the 100 built-in puzzles (go:embed `levels.txt`), `testdata/000.txt`
  and `testdata/hard-000.txt` (pinned Boxoban copies: offline fidelity test and the
  solver's puzzle source), LICENSE (Apache-2.0) shipped beside.
- `internal/levelset` — standard level files (`.xsb`/`.sok`/`.txt`) into a `Set` (title,
  stable progress ID, levels): titles/`;` comments/blank-line splits, ragged rows padded,
  wall-closed and box=goal validation, errors name file and level; `Builtin()` describes
  the embedded set the same way.
- `internal/solver` — the program's own solver: A* over pushes with dead-square
  precompute, frozen-box pruning and a Hungarian min-cost box→goal assignment heuristic;
  `SolveRows`/`Solve` → steps, `Steps()` prints one line of `l u r d` (upper = push),
  `ErrNoSolution` when the position cannot be solved.
- `internal/progress` — JSON store per level set under `$XDG_DATA_HOME/qwenban/`
  (default `~/.local/share/qwenban/`; built-ins `builtin.json`, a file set
  `file-<first 16 hex of sha256 of its abs path>.json`); best result per level (moves,
  then pushes); best-effort: unreadable = nothing solved yet, unwritable = play on unmarked.
- `internal/tui` — terminal only: raw mode + alternate screen via x/term, level list
  (`✓ best N moves` marks), board + status line, keys (arrows/WASD, `h` hint via the
  solver, `u` undo, `r` restart, Enter, Esc, `q`), resize redraw; records solves in the
  progress store; drives sokoban over a levelset. No game logic lives here.

Dependencies: main → levelset, solver, sokoban, tui; tui → levelset, progress, sokoban,
solver; levelset → levels, sokoban; solver → sokoban; sokoban, levels, progress depend
on nothing. Core never depends on a frontend.
```go
// internal/sokoban
type Dir int; const (Up Dir = iota; Down; Left; Right)
type Game struct{ /* grid, player, boxes, moves, pushes, history */ }
func NewLevel(rows string) (*Game, error)
func (g *Game) Move(d Dir) bool // false = blocked, counts no move
func (g *Game) Undo() bool
func (g *Game) Restart()
func (g *Game) Solved() bool
func (g *Game) Moves() int
func (g *Game) Pushes() int
func (g *Game) Rows() []string // chars: # @ + $ * . space
func (g *Game) Board() Board   // snapshot for the solver
// internal/levels
func All() []string // All()[0] = level 1 … All()[99] = level 100
func Count() int
// internal/levelset
type Set struct{ Name string; ID string; Levels []string }
func Parse(data, name string) (*Set, error)
func LoadFile(path string) (*Set, error)
func Builtin() *Set
// internal/solver
var ErrNoSolution = errors.New("no solution")
type Step struct{ /* push + walk */ }
func Solve(b sokoban.Board) ([]Step, error)
func SolveRows(rows string) ([]Step, error)
func Steps(steps []Step) string // one line of l u r d, upper = push
// internal/progress
type Result struct{ Moves, Pushes int }
func (r Result) Better(other Result) bool // fewer moves, then fewer pushes
type Store struct{ Dir string }
func Default() (*Store, error)
func (s *Store) Load(setID string) map[int]Result
func (s *Store) Record(setID string, level int, r Result) error
func (s *Store) Levels(setID string) []int
// internal/tui
func Run(set *levelset.Set, startLevel int) error // nil = quit cleanly, terminal restored
// main.go
func parseMoves(s string) ([]sokoban.Dir, error) // l u r d any case; bad letter → error
```

Tests: sokoban_test.go (bad input, render chars, block/push/undo/restart/solved);
levels_test.go (all 100 vs testdata/000.txt row for row + shape); levelset_test.go
(file parsing, validation errors name file and level); solver_test.go (solves and
replays); progress_test.go (store round-trip, best result); tui_test.go (render: full
board, solved line, list window) + renderlist_test.go (a small file lists only its own
levels); main_test.go (parseMoves). Checks: ./verify.sh (gofmt, vet, build, test) +
checks/m1–m8.sh (CHECKS.md, one per ACCEPTANCE milestone). CI
(.github/workflows/ci.yml: ./verify.sh + headless outcomes + the solver outcome on a
few puzzles of each vendored set, solutions replayed). Release
(.github/workflows/release.yml): v* tag checked against VERSION → linux amd64 build
stamped with the tag's version → GitHub Release with the CHANGELOG section as notes;
`--version` prints the tag's version.
