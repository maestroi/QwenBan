# Changelog

## 0.1.0

First release: `qwenban`, a terminal Sokoban game in Go.

- 100 built-in levels: puzzles 0-99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (pinned commit 78011d8), embedded in the binary;
  Apache-2.0 LICENSE shipped next to them.
- Terminal UI on the alternate screen: level list 1-100, board with the
  standard Sokoban characters, status line `Level N/100  moves M  pushes P`,
  redraw in place including on resize, terminal restored on exit.
- Arrows or WASD to move and push; `u` undo, `r` restart (both work after
  solved); solved status line chains Enter to the next level, back to the
  list after 100.
- `--level N` starts a level directly; `--version` prints the version;
  bad input gives a one-line error and exit 1.
- Headless mode `--headless --level N --moves lurd...` prints the final board
  and `solved`/`not solved`, for checks without a terminal.
- CI on push/PR (`./verify.sh`: build, vet, gofmt, tests, plus headless
  checks) and a `v*`-tag release workflow (tag must match the manifest
  version, linux/amd64 binary, CHANGELOG section as notes).