# Changelog

## 0.1.0 - 2026-12-16

First release of `qwenban`, a Sokoban game in the terminal.

- 100 built-in levels: puzzles 0-99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (pinned commit, Apache-2.0, LICENSE.txt
  shipped next to the levels), embedded in the binary.
- Level list (1-100 on a 10x10 grid): arrows/WASD move the selection,
  Enter starts, `q`/Esc quits and restores the terminal exactly.
- Play screen: standard Sokoban characters, status line
  `Level N/100  moves M  pushes P`, arrows/WASD move, `u` undo (a push is
  undone with the box), `r` restart, Esc to the list, both keep working
  after solving; when solved, `Solved in M moves, P pushes. Enter: next
  level` and Enter starts the next level (after 100, back to the list).
- Blocked moves (into a wall, or a push into a wall/box) do nothing and
  count no move. Alternate screen, redrawn in place; resize redraws.
- `--level N` starts a level directly; `--version` prints the version.
- Headless mode for checks without a terminal: `--headless --level N
  --moves luRd...` prints the final board and `solved`/`not solved`,
  exit 0; bad letter/level/flag gives a one-line error and exit 1, never
  a panic.
- CI on push/PR (build, vet, test, gofmt, headless outcomes); a `v*` tag
  builds the linux amd64 binary and publishes a GitHub Release with this
  section as notes.
