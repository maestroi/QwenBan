# ARCHITECTURE

Repo today: the module and every file below exist and `./verify.sh` passes;
the notes below match the code as it is now.

## Modules: one Go module `qwenban`, package main at repo root, split by file
- `main.go` — subcommands (`solve FILE`, `play FILE`) and flags (`--level N`, `--version`, `--headless --moves`, `--file`), dispatch, one-line errors, exit 1.
- `game.go` — pure Sokoban rules: board of any rectangular size, move/push, undo, restart, solved, counters. No I/O.
- `levels.go` — the 100 built-in levels; `; N` block parser for the pinned file.
- `levelsfile.go` — `ParseLevelFile`: standard `.xsb`/`.sok`/`.txt` parsing (blank/comment-separated runs of board rows, `#` padding) plus validation (one player, boxes = goals, closed by walls); errors name file and level.
- `solver.go` — `SolveBoard`: A* over push states (sorted boxes + canonical player cell), simple-deadlock and freeze-deadlock pruning, push-graph precomputation, full letter reconstruction (walks + pushes) and the pushes behind them.
- `headless.go` — apply `l u r d` letters to a level (built-in or `--file`), print board rows then `solved`/`not solved`.
- `progress.go` — best moves per level per level set, JSON under `$XDG_DATA_HOME/qwenban/`, file named by sha256 of the set's key.
- `ui.go` — level list (with `✓ best N moves` marks), play screen, `h` hint, raw mode (golang.org/x/term), redraw on resize, quit restores terminal.
Dependencies: main → all; ui, headless → game, levels, levelsfile, solver; solver, progress → nothing but game data. Core never touches the UI.

## Interfaces
```go
type Board struct{ ... } // walls, goals, boxes, player, history, counters, any size
func NewBoard(rows []string) (*Board, error)
func (b *Board) Move(d Dir) bool // false = blocked, nothing changes; Dir: l u r d, upper = push
func (b *Board) Undo() bool; func (b *Board) Reset(); func (b *Board) Solved() bool
func (b *Board) Draw() []string // # @ + $ * . space; func (b *Board) Moves() / Pushes() int
func Level(n int) ([]string, error)                                  // levels.go, n 1..100
func ParseLevelFile(path string) ([][]string, error)                 // levelsfile.go
func SolveBoard(b *Board) (string, []PushInfo, bool)                 // solver.go: letters, pushes, ok
func RunHeadless(level int, moves string) (string, int)              // headless.go, output, exit code
func RunUI(start int) error; func RunUIFile(levels [][]string, path string) error
func loadProgress(key string) *progress; (*progress).record / save / best
```

## Tests, checks, reference data
- Tests: `game_test.go` (rules/counters), `levels_test.go` (all 100 boards vs the pinned URL, skip offline), `levelsfile_test.go` (wiki/classic/Boxoban files, padding, bad-file errors), `solver_test.go` (wiki example, sealed level, walk-around, mid-game hint, all 100 built-ins, classic file), `main_test.go` (bad flag/level/letter → one line, exit 1).
- Data: `levels/boxoban000.txt` (pinned commit, first 100 puzzles, go:embed) + `levels/LICENSE` (Apache-2.0) + `testdata/solutions.txt` (vectors, upper = push) + `testdata/wiki.xsb`, `testdata/classic.xsb` (two-level classic file: the Wiki example and a 20×10 eight-box level).
- Checks: `./verify.sh` (build/vet/test/gofmt); `.github/workflows/ci.yml` (runs `./verify.sh`, the headless checks and the solver checks — first puzzle of each pinned Boxoban set fetched, solved, replayed); `.github/workflows/release.yml` on a `v*` tag (linux/amd64 binary, tag must match the manifest version, Release notes from the CHANGELOG section).