# Architecture — qwenban

One Go module at the root (`github.com/openloop/qwenban`, Go 1.27),
built with `go build -o qwenban .`. Standard library only, plus
`golang.org/x/term` for raw terminal mode.

## Modules

- `main` (root, `main.go`): CLI flags (`--level`, `--headless`,
  `--moves`, `--version`, plus Go's `-h`/`--help`), the `solve`
  and `play` subcommands for level files, one-line errors with
  exit code 1 for bad input, headless dispatch, and the default
  version `0.2.0` (overridden at release time with
  `-ldflags "-X main.version=<tag>"`). Wiring only.
- `internal/game`: pure Sokoban core — parse, move/push, undo,
  restart, solved, counters, row rendering. No I/O or terminal.
  History is a stack of snapshots, so `Undo` restores a pushed box
  and the counters exactly.
- `internal/levels`: embed/load the 100 built-in Boxoban puzzles
  (level N = puzzle N-1 of `unfiltered/test/000.txt` at commit
  `78011d8c86ad423bfb2e1005012393b4c3c24409`). No game logic; the
  data lives in `data/levels.txt` with the upstream Apache-2.0
  `LICENSE` next to it, embedded at build time and never fetched
  at runtime.
- `internal/levelfile`: parse standard `.xsb`/`.sok`/`.txt`
  files (levels separated by blank lines or non-board lines,
  ragged rows) and validate them: parseable, equal box/goal
  counts, closed by walls. Errors name the file and level.
- `internal/solver`: push-based A* solver over box positions
  and the player's reachable region, with wall-aware
  box-to-goal assignment heuristic and corner/2×2 deadlock
  pruning; returns the move string and the first push.
- `internal/progress`: best (fewest) moves per level, stored
  as JSON under `$XDG_DATA_HOME/qwenban/` (default
  `~/.local/share/qwenban/`), one file per source (built-in or
  a custom file's absolute path).
- `internal/tui`: raw-mode alternate-screen UI — level list, play
  screen, keys (including `h` hints computed with `internal/solver`),
  progress marks in the list, resize redraw (SIGWINCH), terminal
  restore on every exit path (cursor shown, alternate screen
  left). Uses `internal/game` only through `*game.Game` values
  from the loader callback.

## Interfaces

```go
type Dir rune // 'u', 'd', 'l', 'r' (Up, Down, Left, Right)
func Parse(rows []string) (*Game, error)          // internal/game
func (g *Game) Move(d Dir) bool                   // false = blocked, no count
func (g *Game) Undo() bool                        // false = nothing to undo
func (g *Game) Restart()
func (g *Game) Solved() bool
func (g *Game) Counts() (moves, pushes int)
func (g *Game) Rows() []string                    // the level's rows, standard characters

const Count = 100
func Load(n int) ([]string, error)                // internal/levels; 1-100

func Run(start int, load func(int) (*game.Game, error)) error // internal/tui
// start = 0 means the level list; otherwise start directly at that level.
func RunFile(title string, levels [][]string, source string) error // internal/tui
// custom level file: title is the file name, source keys progress.
```

Headless mode (`main.runHeadless`) validates every move letter before
playing anything, so a bad letter is a one-line error with no board
printed; blocked moves do nothing, as in the game.

## Dependencies

`main -> game, levels, levelfile, solver, tui`; `tui -> game,
solver, progress` (loader callback); `levelfile -> game`;
`levels, solver, progress ->` stdlib only; `game ->` stdlib only.
The core never imports a frontend, `levels`, or `x/term`.

## Tests, checks, reference data

Tests beside code (`main_test.go`, `internal/game/*_test.go`,
`internal/levels/*_test.go`, `internal/levelfile/*_test.go`,
`internal/solver/*_test.go`, `internal/progress/*_test.go`;
`internal/tui` has no test files).
`./verify.sh` runs gofmt, `go build`, `go vet` and `go test ./...`.
Acceptance checks live in `checks/m1.sh` … `m11.sh` and
`checks/v2-m1.sh` … `v2-m8.sh` (driving the binary with
`openloop play` where a terminal is needed) and are not part of
`verify.sh`. CI (`.github/workflows/ci.yml`) runs `./verify.sh`
plus the individual build/vet/test/gofmt, headless and solver
smoke checks on push and pull request; the release workflow
(`.github/workflows/release.yml`) builds linux/amd64 from a `v*` tag
whose version must match `main.go` and publishes the matching
CHANGELOG section as the release notes. Reference data:
`internal/levels/data/` — first 100 puzzles of pinned Boxoban
`unfiltered/test/000.txt` plus Apache-2.0 `LICENSE`, embedded,
never fetched at runtime.
