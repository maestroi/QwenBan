# ARCHITECTURE — qwenban (Go Sokoban TUI)
No code exists yet (docs only). Simplest structure that reaches the goal: one Go module `qwenban`, four packages, stdlib + golang.org/x/term.
- `main.go` (package main): flags (`--level`, `--version`, `--headless --moves`), one-line errors/exit 1, dispatch to headless or TUI. Create.
- `game/`: pure Sokoban logic — parse, move/push, undo, move+push counters, solved; no terminal I/O. Create.
- `levels/`: first 100 Boxoban puzzles embedded via go:embed (`boxoban000.txt`) + Apache-2.0 `LICENSE`. Create.
- `tui/`: level list, board draw, raw mode + alternate screen, resize redraw, undo/restart keys. Create.
Interfaces:
```go
// game
type Dir int // Up Down Left Right
func ParseLevel(text string) (Level, error)
func NewState(l Level) *State
func (s *State) Move(d Dir) bool // false = blocked, counts nothing
func (s *State) Undo() bool
func (s *State) Solved() bool
func (s *State) Rows() []string // drawn with @ + $ * . chars
func (s *State) Moves() int; func (s *State) Pushes() int
// levels
const Count = 100
func Get(n int) (game.Level, error) // n 1..100 = puzzle n-1
// tui
func Run(startLevel int) error // 0 = list, else level N
```
Dependencies: main → tui, game, levels; tui → game; levels → game; game → stdlib only. Core never depends on the frontend.
Tests/data: `game/game_test.go` (logic incl. puzzle-0 fixture), `levels/levels_test.go` (diffs embedded 100 levels against pinned 000.txt at commit 78011d8); headless/TUI checks run the built binary via CI and `openloop play`. Reference data: pinned URLs in REFERENCES.md; shipped levels + LICENSE in `levels/`; never commit the built binary (not in .gitignore yet).