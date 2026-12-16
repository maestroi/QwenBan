# ARCHITECTURE

Repo today: the module and every file below exist and `./verify.sh` passes;
the notes below match the code as it is now.

## Modules: one Go module `qwenban`, package main at repo root, split by file
- `main.go` — flags (`--level N`, `--version`, `--headless --moves`), dispatch, one-line errors, exit 1.
- `game.go` — pure Sokoban rules: board, move/push, undo, restart, solved, counters. No I/O.
- `levels.go` — the 100 built-in levels; `; N` block parser for the pinned file.
- `headless.go` — apply `l u r d` letters to a level, print board rows then `solved`/`not solved`.
- `ui.go` — level list, play screen, raw mode (golang.org/x/term), redraw on resize, quit restores terminal.
Dependencies: main → all; ui, headless → game, levels; game, levels depend on nothing. Core never touches the UI.

## Interfaces
```go
type Board struct{ ... } // walls, goals, boxes, player, history, counters
func NewBoard(rows []string) (*Board, error)
func (b *Board) Move(d Dir) bool // false = blocked, nothing changes; Dir: l u r d, upper = push
func (b *Board) Undo() bool; func (b *Board) Reset(); func (b *Board) Solved() bool
func (b *Board) Draw() []string // # @ + $ * . space; func (b *Board) Moves() / Pushes() int
func Level(n int) ([]string, error)                     // levels.go, n 1..100
func RunHeadless(level int, moves string) (string, int) // output, exit code
func RunUI() error
```

## Tests, checks, reference data
- Tests: `game_test.go` (rules/counters), `levels_test.go` (all 100 boards vs the pinned URL, skip offline), `main_test.go` (bad flag/level/letter → one line, exit 1).
- Data: `levels/boxoban000.txt` (pinned commit, first 100 puzzles, go:embed) + `levels/LICENSE` (Apache-2.0) + `testdata/solutions.txt` (vectors, upper = push).
- Checks: `./verify.sh` (build/vet/test/gofmt); `.github/workflows/ci.yml` (runs `./verify.sh` + the headless checks, with a Go build cache); `.github/workflows/release.yml` on a `v*` tag (linux/amd64 binary, tag must match the manifest version, Release notes from the CHANGELOG section).
