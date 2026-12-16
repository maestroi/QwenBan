# Architecture — qwenban (Go Sokoban TUI)

One Go module `qwenban`, package `main` at the repo root (GOAL pins `go build -o qwenban .`).
The version lives in `main.go` (`const version = "0.2.0"`); the release workflow checks a
pushed `v*` tag's `--version` against it. Files (no packages below root; one job each):

- `main.go` — CLI: parse `--level N`, `--version`, `--headless --moves`, `solve FILE`, `play FILE`; exit 1 + one line on bad input.
- `game.go` — core rules: board state, moves/pushes, undo/restart, solved check. No I/O, no TTY.
- `levels.go` — `//go:embed levels.txt`; parse `; N` puzzles; `Level(n)` returns the parsed board.
- `levelfile.go` — `ParseLevelFile(path)`: standard level files (`.xsb`/`.sok`/`.txt`); board-char rows split by blank lines or non-board lines (titles, `;` comments), ragged rows padded; validates each level (one player, boxes == goals, closed by walls via flood fill); one-line errors naming file and level.
- `solver.go` — `Solve(b)`: A* over pushes; state = sorted box squares + the player's canonical (smallest-square) reachable region; static dead squares (fixpoint from the goals), freeze detection on pushes, heuristic = cheapest box-to-goal assignment over per-goal BFS distances; returns the solution line (walks lower case, pushes upper case) and its first push — what the `h` hints name. Deterministic tie-breaks.
- `progress.go` — `progressStore`: per-level-file best results (`bestResult`), keyed `builtin` for the embedded levels, else the file's sanitized path + short hash; `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`); atomic tmp+rename writes; keeps the fewest moves.
- `headless.go` — apply move letters to a game, print board + `solved`/`not solved`.
- `tui.go` — level sources (built-in or a file's boards, `runTUISource`): list screen (grid of levels, stride 10, `✓` marks, best line), play screen, hint key `h` (status line + reverse-video mark on the hinted box; stuck message), key loop, alt-screen + raw mode (golang.org/x/term), redraw on resize (SIGWINCH).
- `levels.txt` — puzzles 0–99 of Boxoban 000.txt, one `; N` block each; `LICENSE.txt` beside it (Apache-2.0).
- `testdata/` — level files the checks solve: `wiki.xsb`, `classic.xsb` (wiki + 20x10 eight-box), `level20x10.xsb`, `boxoban-mini.xsb`, `unfiltered-01..10.xsb`, `hard-01..10.xsb`, `deadlock.xsb`, `corner.xsb`, `unsolvable.xsb`.

Interfaces between them:

```go
type Board struct { w, h int; grid []byte; goals []bool; boxes [][2]int; px, py int }
func Parse(rows []string) (Board, error)    // one puzzle's rows
func (b Board) Render() []string            // standard chars, one string per row
type Game struct { b, start Board; moves, pushes int; hist []histEntry }
func NewGame(b Board) *Game
func (g *Game) Board() Board; func (g *Game) Moves() int; func (g *Game) Pushes() int
func (g *Game) CanUndo() bool
func (g *Game) Move(dx, dy int) bool        // false = blocked, counts nothing
func (g *Game) Undo(); func (g *Game) Restart(); func (g *Game) Solved() bool
func Level(n int) (Board, error)            // levels.go: level N is puzzle N-1
func ParseLevelFile(path string) ([]Board, error)  // levelfile.go
func Solve(b Board) (sol string, first *push, ok bool) // solver.go; !ok = no solution
type progressStore struct { ... }           // progress.go: Best(level), Record(level, r), Save()
```

Dependencies: `main`, `headless`, `tui` depend on `game`, `levels`, `levelfile`, `solver`, `progress`;
`levelfile` and `solver` depend on `game`'s `Board`/`Parse`; `game` and `levels` depend on nothing
else. Core logic (`game.go`, `levels.go`, `levelfile.go`, `solver.go`, `progress.go`) never touches
the terminal or flags.

Tests/checks: `game_test.go`, `levels_test.go`, `levelfile_test.go`, `solver_test.go` at the root
(stdlib `testing`); `levels_test` fetches the pinned 000.txt and diffs all 100 levels against the
embedded copy; `solver_test` replays every solver output on its board (testdata's twenty Boxoban
puzzles plus classic) and checks the dead positions. `verify.sh` = build + vet + test + gofmt.
TUI checked via `openloop play` (and tmux for escape codes), logic via `--headless`. CI/release per
GOAL.md ("Done means").