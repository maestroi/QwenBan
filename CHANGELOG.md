# Changelog

## 0.1.0

First release of `qwenban`, a Sokoban game for the terminal:

- 100 puzzles built in: levels 1–100 are puzzles 0–99 of DeepMind's Boxoban
  test set (`unfiltered/test/000.txt`, Apache-2.0; licence shipped in
  `levels/LICENSE`).
- Level list (arrow keys or W/S, Enter to play), 10×10 boards drawn with the
  standard Sokoban characters, `Level N/100  moves M  pushes P` status line.
- Moves with arrows or WASD, box pushing, `u` undo (pushes undone with their
  box), `r` restart, solved line with `Enter: next level`, Esc back to the
  list, `q` quit; the terminal is left exactly as it was.
- Headless mode for scripts and checks:
  `qwenban --headless --level N --moves <l u r d letters>` prints the final
  board and `solved`/`not solved` (upper case letters mark pushes).
- `qwenban --level N` starts a level directly; `qwenban --version` prints the
  version. Bad input gives a one-line error and exit code 1.
- CI on push and pull request; pushing a `v*` tag builds the linux/amd64
  binary and publishes a GitHub Release with the CHANGELOG section as notes.
