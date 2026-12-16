# Changelog

## 0.1.0

First release.

- 100 built-in levels: puzzles 0–99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (pinned commit, Apache-2.0), embedded via
  `go:embed` with the license shipped next to them.
- Terminal play: level list (arrows/W-S, Enter), board with the standard
  Sokoban characters, status line `Level N/100  moves M  pushes P`,
  arrows/WASD movement with box pushing, `u` undo, `r` restart, `Esc` back
  to the list, `q` quit; alternate screen, terminal restored on quit,
  redraw on resize.
- Solved line `Solved in M moves, P pushes. Enter: next level`; Enter
  advances, after level 100 back to the list.
- Headless mode: `--headless --level N --moves <l,u,r,d letters>` prints
  the final board and `solved`/`not solved`.
- `--level N` starts a level directly; `--version` prints the version; bad
  inputs give one-line errors and exit code 1.