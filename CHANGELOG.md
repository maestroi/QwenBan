# Changelog

## 0.1.0

First release — the version GOAL.md ends with; the manifest, this section
and the suggested tag all say 0.1.0. What it gives a user:

- 100 built-in levels: puzzles 0–99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (pinned commit, Apache-2.0), embedded via
  `go:embed` with the license shipped next to them (`levels/LICENSE`).
- Terminal play: level list (arrows/W-S, Enter), board with the standard
  Sokoban characters, status line `Level N/100  moves M  pushes P`,
  arrows/WASD movement with box pushing, `u` undo, `r` restart, `Esc` back
  to the list, `q` quit; alternate screen, terminal restored on quit,
  redraw on resize.
- Solved line `Solved in M moves, P pushes. Enter: next level`; Enter
  advances, after level 100 back to the list. Undo and restart keep working
  after the level is solved.
- Headless mode: `--headless --level N --moves <l,u,r,d letters>` prints
  the final board and `solved`/`not solved`; a letter that is no move gives
  a one-line error and exit code 1, a blocked move does nothing.
- `--level N` starts a level directly; `--version` prints the version; bad
  inputs give one-line errors and exit code 1, never a panic.
- CI and release plumbing: GitHub Actions runs build, vet, test, gofmt and
  headless checks on every push and pull request; pushing a `v*` tag builds
  the linux x86_64 binary and publishes it as a GitHub Release with this
  section as the notes (the tag must match the manifest version).
