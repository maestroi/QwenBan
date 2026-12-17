# ARCHITECTURE — qwenban (stdlib + golang.org/x/term; as built)
## Packages
- `.` (main.go): flags, alternate-screen UI, level list, key loop, redraw, terminal save/restore. Job: drive and draw.
- `internal/game`: pure Sokoban rules — move/push/undo/restart, solved check, counters, board render (`# @ + $ * .`). No I/O, fully testable.
- `internal/levels`: go:embed levels; parse Boxoban text; level N = puzzle N-1; ships `internal/levels/boxoban.txt` + `LICENSE` (Apache-2.0), pinned copy in `testdata/000.txt`.

## Interfaces
```go
// main
func parseFlags(args []string) (opts, error) // --level --headless --version --moves
// internal/levels
func Level(n int) ([]string, error)   // 1-based; error outside 1..100
// internal/game
type State struct{ ... }
func New(level []string) *State
func (s *State) Move(dir Dir) bool    // false = blocked, counts no move
func (s *State) Undo() bool
func (s *State) Restart()
func (s *State) Solved() bool
func (s *State) Moves() int
func (s *State) Pushes() int
func (s *State) Render() []string
```

## Dependencies
main → internal/game, internal/levels; game and levels depend on nothing; never the reverse.

## Tests, checks, reference data
- Tests beside code: `game_test.go` (rules/undo/blocked), `levels_test.go` (M3 diff vs pinned file), `main_test.go` (flags, headless); reference data: pinned fetch `internal/levels/testdata/000.txt`, shipped source `internal/levels/boxoban.txt`.
- Gate: `verify.sh` (gofmt, vet, build, test); CI also runs the headless outcome.