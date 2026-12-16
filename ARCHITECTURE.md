# ARCHITECTURE — qwenban (Go Sokoban TUI)

One Go module `qwenban`, four packages, stdlib + golang.org/x/term.
The core never depends on the frontend.
- `main.go` (package main): flags (`--level`, `--version`,
  `--headless --moves`), one-line errors/exit 1, dispatch to headless
  or TUI. `version` is a var the release build overrides with
  `-ldflags "-X main.version=<tag>"`.
- `game/`: pure Sokoban logic — parse, move/push, undo, move+push
  counters, solved, Rows(); no terminal I/O. `game_test.go` covers the
  puzzle-0 fixture, blocked moves, push/undo and the characters.
- `levels/`: first 100 Boxoban puzzles embedded via go:embed
  (`boxoban000.txt`, puzzles 0–99 of the pinned 000.txt) + Apache-2.0
  `LICENSE`; `Get(n)` maps level N to puzzle N−1.
- `tui/`: level list, board draw, raw mode + alternate screen, resize
  redraw (SIGWINCH), undo/restart keys, terminal restored on exit.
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
func DirFromLetter(c byte) (Dir, bool)
// levels
const Count = 100
func Get(n int) (game.Level, error) // n 1..100 = puzzle n-1
// tui
func Run(startLevel int) error // 0 = list, else level N
```
Dependencies: main → tui, game, levels; tui → game; levels → game;
game → stdlib only. Tests/data: `game/game_test.go`,
`levels/levels_test.go` (shape, range, puzzle-0 rows); headless/TUI
checks run the built binary via CI, `checks/m*.sh` and `openloop play`.
Reference data: pinned URLs in REFERENCES.md; shipped levels + LICENSE
in `levels/`; the built binary is git-ignored, never committed.