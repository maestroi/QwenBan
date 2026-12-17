# ARCHITECTURE — qwenban

No code in the tree yet (docs only). PLAN.md item 1 restores the verified implementation from `refs/pull/16/head` (30426a2); the layout below is what it carries — align the restore to these interfaces.

## Modules — one Go module `qwenban`, built with `go build -o qwenban .` at the repo root
- `main.go` (package main): CLI — flags (`--level`, `--version`, `--headless --moves`), one-line errors + exit 1, dispatch headless vs TUI.
- `game/`: pure Sokoban rules — state, moves/pushes, undo, restart, counters, solved test; no terminal I/O.
- `levels/`: built-in data — embeds Boxoban `000.txt` puzzles 0–99 + Apache-2.0 LICENSE; serves rows per level.
- `tui/`: terminal UI — level list, in-place board + status drawing (alternate screen, raw keys, resize redraw); drives game.

## Interfaces between them
```go
package game
type Dir int // Left/Up/Right/Down
func Parse(rows []string) (*State, error)
func (s *State) Move(d Dir) (pushed bool) // blocked move = no-op, returns false
func (s *State) Undo(); func (s *State) Reset()
func (s *State) Rows() []string; func (s *State) Solved() bool
func (s *State) Moves() int; func (s *State) Pushes() int

package levels
const Count = 100
func Rows(n int) []string // n is 1..Count; error outside

package tui
func Run(startLevel int) // 0 = open list; returns after quit
```

## Dependencies — main → {game, levels, tui}; tui → {game, levels}; levels → game (Parse); game → stdlib only. Core logic never imports the TUI.

## Tests, checks, reference data — unit tests beside the code (`game/game_test.go`, `levels/levels_test.go`; `go test ./...`); acceptance checks `checks/m1.sh`…`m8.sh`, repo gate `./verify.sh`, CI `.github/workflows/ci.yml`; data `levels/boxoban000.txt` + `levels/LICENSE` (pinned commit 78011d8 per REFERENCES.md, re-fetched and diffed by checks/m2.sh).
