# Changelog

All notable changes to qwenban are listed in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the project uses semantic versioning.

## [0.1.0] - 2026-12-20

### Added
- Sokoban game for the terminal in Go (standard library plus `golang.org/x/term`).
- 100 Boxoban levels built into the binary: puzzles 0–99 of
  `unfiltered/test/000.txt` from Google DeepMind's Boxoban set at the pinned
  commit, with its Apache-2.0 licence in `internal/levels/LICENSE`.
- Level list screen (levels 1–100) with arrow/W/S selection, Enter to start and
  `q`/Esc to quit, restoring the terminal on exit.
- Play screen drawn with the standard Sokoban characters (`# @ + $ * .` and
  space) and a status line `Level N/100  moves M  pushes P` with the keys.
- Movement with arrow keys or W A S D; pushes into floor or goals; blocked
  moves count nothing; resize redraws the board.
- `u` undo (pushes undone with the box, repeatable) and `r` restart, both still
  working after the level is solved; Enter goes to the next level after solving,
  and back to the list after level 100.
- `--level N` to start a level directly and `--version` to print the version;
  a level outside 1–100, unknown flags and `--moves` without `--headless` give a
  one-line error and exit code 1.
- Headless mode `--headless --level N --moves <moves>`: plays `l u r d` moves
  (either case), prints the final board and a last line `solved` or `not solved`,
  exit 0; an invalid move letter is a one-line error with exit 1.
- GitHub Actions CI on push and pull requests: `gofmt -l`, `go build`, `go vet`,
  `go test ./...` and headless outcome checks on levels 1, 2 and 100.
- `v*` tag release workflow: builds the linux amd64 binary
  (`qwenban-linux-amd64`) with the tag as its version and publishes a GitHub
  Release with the matching CHANGELOG section as notes.
- README with install, keys, headless mode, level source and licence, and
  `scripts/check_levels.sh` to compare all 100 built-in levels with the pinned
  Boxoban file.
