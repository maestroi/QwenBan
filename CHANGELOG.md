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
- CI on push and PR: go build, go vet, go test, empty `gofmt -l`, headless outcomes;
  `v*` tag builds the linux amd64 binary and publishes a GitHub Release with this
  section as notes.