# ARCHITECTURE.md

**Current state:** docs-only (GOAL, ACCEPTANCE, REFERENCES, TOOLS, verify.sh, .gitignore). No code, no go.mod, no levels/ — everything below is to be created, so nothing needs changing.

## Structure — one Go module `qwenban`, root main builds with `go build -o qwenban .`
- `main.go` — flags (--level, --headless, --moves, --version), one-line-error + exit-1 policy, dispatch to game (headless) or ui.
- `levels/` — vendored 000.txt (puzzles 0–99) + Apache-2.0 LICENSE, `go:embed`; serves rows for levels 1–100.
- `game/` — pure rules: push mechanics, move/push counters, undo stack, solved check; no I/O, no deps.
- `ui/` — terminal only: raw mode + alternate screen, level list, play screen, resize redraw; sole user of x/term.
- Tests live beside code (`game/game_test.go`, `levels/levels_test.go`); reference data = `levels/000.txt` (pinned commit); CI = `.github/workflows/ci.yml`; local gate = verify.sh.

## Interfaces
```go
// levels
func Rows(n int) ([]string, error)     // 1..100 → the 10 rows; error outside range
// game (depends on nothing)
func New(rows []string) (*Game, error)
func (g *Game) Move(dir uint8) bool    // false = wall/blocked, nothing counted
func (g *Game) Undo(); func (g *Game) Restart()
func (g *Game) Solved() bool; func (g *Game) Moves() int; func (g *Game) Pushes() int
func (g *Game) Rows() []string         // board in # @ + $ * . and space
// ui (sole x/term user)
func Select() (int, bool)              // level list; ok=false → quit, terminal restored
func Play(n int)                       // play screen until q/Esc; redraws on resize
```

## Dependency direction — one way: main → {levels, game, ui}; ui → {game, levels}; game, levels → nothing. Core logic never depends on the frontend.
