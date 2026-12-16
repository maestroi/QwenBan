# Changelog

## 0.1.0

First release.

- 100 built-in levels: the first 100 puzzles of DeepMind's Boxoban "unfiltered test"
  set, embedded in the binary (Apache-2.0, LICENSE beside the level data).
- Terminal game: level list, board with status line, arrows/WASD move and push,
  `u` undo, `r` restart, solved → Enter for the next level; alternate screen,
  resize redraw, terminal left as it was on quit.
- Headless playback: `qwenban --headless --level N --moves <l u r d>` prints the final
  board and `solved`/`not solved`.
- TRY-IT.md: a step-by-step guide for checking the game yourself, with the exact keys
  and real output for every step.
- CI on push and PR: `./verify.sh` (empty `gofmt -l`, go vet, go build, go test ./...)
  with a cached build, plus headless outcomes on levels 1 and 100.
- `v*` tag: the tag is checked against VERSION, the linux amd64 binary is built
  (stamped with the tag's version) and published as a GitHub Release with this
  section as notes.
