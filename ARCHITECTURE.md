# ARCHITECTURE.md

**Current state:** the game exists — module `qwenban` at the repo root, built
with `go build -o qwenban .`; levels vendored; CI and release workflows in
place. Version 0.1.0.

## Structure — one Go module `qwenban`, root main builds with `go build -o qwenban .`
- `main.go` — flags (--level, --headless, --moves, --version), one-line-error + exit-1 policy, dispatch to game (headless) or ui.
- `levels/` — vendored 000.txt (puzzles 0–99, pinned commit, verbatim) + Apache-2.0 LICENSE, `go:embed`; serves rows for levels 1–100.
- `game/` — pure rules: push mechanics, move/push counters, undo stack, restart, solved check; no I/O, no deps.
- `ui/` — terminal only: raw mode + alternate screen, level list, play screen, SIGWINCH redraw; sole user of x/term besides main's IsTerminal check.
- Tests live beside code (`game/game_test.go`, `levels/levels_test.go`, root `main_test.go`); CI = `.github/workflows/ci.yml`, release = `.github/workflows/release.yml` (v* tag → linux/amd64 build + GitHub Release with the CHANGELOG section as notes), local gate = verify.sh.

## Interfaces
```go
// levels
func Rows(n int) ([]string, error)     // 1..100 → the 10 rows; error outside range
// game (depends on nothing)
func New(rows []string) (*Game, error)
func (g *Game) Move(dir Dir) bool      // false = wall/blocked, nothing counted
func (g *Game) Undo(); func (g *Game) Restart()
func (g *Game) Solved() bool; func (g *Game) Moves() int; func (g *Game) Pushes() int
func (g *Game) Rows() []string         // board in # @ + $ * . and space
func DirFromLetter(c byte) (Dir, bool) // l u r d, either case
// ui (sole x/term user besides main)
func Run(startLevel int) error         // startLevel <= 0 → list; terminal left as found
```

## Dependency direction — one way: main → {levels, game, ui}; ui → {game, levels}; game, levels → nothing. Core logic never depends on the frontend.