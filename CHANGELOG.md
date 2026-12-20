# Changelog

All notable changes to qwenban are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/).

## [0.1.0] - 2026-12-20

First release.

### Added

- Sokoban played in the terminal over SSH: level list (levels 1-100)
  and play screens on the alternate screen, with the terminal restored
  on quit and redraw on resize.
- Movement with arrow keys or WASD, pushing boxes only onto floor or
  goals; blocked moves count nothing.
- Undo (`u`) and restart (`r`), working after a level is solved, and a
  solved flow (`Enter` for the next level, back to the list after
  level 100).
- The first 100 Boxoban puzzles (puzzles 0-99 of
  `unfiltered/test/000.txt` at commit
  `78011d8c86ad423bfb2e1005012393b4c3c24409`) built into the binary,
  shipped with the upstream Apache-2.0 LICENSE.
- Headless mode: `--headless --level N --moves <moves>` prints the
  final board and `solved` / `not solved`.
- `--level N` to start directly and `--version`; invalid levels and
  unknown flags give a one-line error and exit code 1. `--help` /
  `-h` prints usage and exits 0.
- CI on push and pull request (`./verify.sh`, build, vet, test,
  gofmt, headless smoke tests, with Go caches) and a tag-triggered
  release workflow building the linux/amd64 binary; the tag must
  match the version in `main.go`.
