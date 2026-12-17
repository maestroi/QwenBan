# ARCHITECTURE.md — qwenban (Go Sokoban, terminal)

Code exists. Layout: single module `qwenban` (go.mod, Go 1.27, deps: golang.org/x/term), 3 packages + root main.

## Modules and their one job
- `game/` — pure Sokoban rules: level parse, move/push, undo, counters, solved test. No I/O. [keep]
- `levels/` — embedded Boxoban puzzles 0–99 (`embed` of boxoban000.txt), `Get(n)`. [keep]
- `tui/` — level list + board screen, raw mode, alt screen, resize; drives game. [keep]
- `main.go` — flags (`--level`, `--version`, `--headless --level N --moves L`), error/exit codes, headless play. [keep]

## Interfaces between them
```go
// game (core, depends on nothing)
type Dir int // Up Down Left Right
func ParseLevel(text string) (Level, error)
func DirFromLetter(c byte) (Dir, bool) // 'l u r d', upper = push
func NewState(l Level) *State
func (s *State) Move(d Dir) bool   // false = blocked, no move counted
func (s *State) Undo() bool // restart: the tui does st = game.NewState(lv)
func (s *State) Solved() bool; func (s *State) Rows() []string
func (s *State) Moves() int; func (s *State) Pushes() int
// levels (depends on game)
const Count = 100; func Get(n int) (game.Level, error)
// tui (depends on game; levels via game.Level passed in)
func Run(startLevel int) error
```

## Dependencies
main → {game, levels, tui}; levels → game; tui → game. Core `game` depends on nothing; never on tui.

## Tests, checks, reference data
- Unit tests beside code: `game/game_test.go`, `levels/levels_test.go` (parse, push/undo, blocked, rows, level 1 = puzzle 0).
- Acceptance checks: `checks/m1.sh`–`m8.sh` + `verify.sh` (build/vet/test/gofmt); CI `.github/workflows/{ci,release}.yml`.
- Reference data: `levels/boxoban000.txt` (Apache-2.0, LICENSE beside it), pinned commit 78011d8… in REFERENCES.md; `/tmp/opencode/boxoban-pin/000.txt` may not persist.

## What should change
Nothing structural; remaining work is behavioral verification of M1–M8 (build clean, headless output, terminal restore, version 0.1.0), not a refactor.
