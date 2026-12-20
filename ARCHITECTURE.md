# ARCHITECTURE

No code exists yet (only docs, verify.sh). Simplest structure; module `qwenban`, build `go build -o qwenban .` at root.

## Modules and jobs (all to be created)
- Root `main` package (`main.go`): CLI flags (`--level`, `--version`, `--headless`), headless play, terminal UI (alt screen, level list, board, undo/restart, resize). Depends on `levels` + `sokoban` only.
- `sokoban/` — pure game logic: board state, move/push/block rules, undo, solved check, rows rendering, solution-letter parsing. No terminal, no deps.
- `levels/` — the 100 built-in Boxoban levels via `go:embed` of `boxoban000.txt`; nothing else.

## Interfaces
```go
package sokoban
type Board struct { /* walls, boxes, goals, player, moves, pushes */ }
func New(rows []string) (*Board, error)        // parses standard chars; error on malformed level
func (b *Board) Move(dir Move) bool            // true if it counted a move; blocked = false
func (b *Board) Undo() bool; func (b *Board) Restart()
func (b *Board) Solved() bool
func (b *Board) Rows() []string                // '#' '@' '+' '$' '*' '.' ' '
func ParseMoves(s string) ([]Move, error)      // 'lurdLURD' only; error otherwise

package levels
func Count() int                               // 100
func Level(n int) ([]string, error)           // n in 1..100, raw rows
```

## Dependencies
root -> levels, sokoban; levels -> (embedded data only); sokoban -> stdlib only. Logic never imports the UI or x/term.

## Data, tests, checks
- `levels/boxoban000.txt`: puzzles 0-99 rows verbatim from pinned Boxoban file; `levels/LICENSE` (Apache-2.0) shipped next to it.
- Tests beside code: `sokoban/*_test.go` (rules, undo, solve via recorded solution), `levels/levels_test.go` (fetches pinned URLs, compares rows + LICENSE), root `*_test.go` (flags, headless).
- Reference data fetched at test time from REFERENCES.md URLs (pinned commit 78011d8...), never committed as build output.
- Checks: `verify.sh` (build/vet/gofmt/test); CI `.github/workflows/ci.yml` + release workflow on `v*`; `README.md`, `CHANGELOG.md`, `.gitignore` (qwenban binary).