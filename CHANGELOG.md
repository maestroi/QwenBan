# Changelog

## [0.1.0] - 2026-12-16

First release of `qwenban`, a Sokoban game for the terminal.

- Install: download the linux amd64 binary `qwenban-linux-amd64` from
  GitHub Releases (every `v*` tag publishes one, with this section as
  the release notes), or build from source with Go 1.27+.
- 100 built-in levels: puzzles 0–99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (commit 78011d8), embedded in the binary;
  the Apache-2.0 LICENSE ships next to them in `levels/`.
- Level list (levels 1–100, arrows/W-S, Enter to start, q/Esc to quit),
  board drawn with the standard Sokoban characters, status line
  `Level N/100  moves M  pushes P`, solved line
  `Solved in M moves, P pushes. Enter: next level`.
- Moves with arrows or WASD, `u` undo (box comes back with the push),
  `r` restart, Esc back to the list, q quits; the terminal is restored
  exactly on exit and the board redraws on resize.
- `qwenban --level N` starts level N directly; `qwenban --version`
  prints the version.
- Headless mode for checks without a terminal:
  `qwenban --headless --level N --moves <letters>` prints the final
  board and `solved`/`not solved`; move letters are `l u r d`, either
  case.
- Bad level numbers, unknown flags and bad move letters give a one-line
  error and exit code 1.