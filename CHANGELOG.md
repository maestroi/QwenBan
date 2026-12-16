# Changelog

## [0.1.0] - 2026-12-16

First release of qwenban, a Sokoban game for the terminal, in Go.

- 100 built-in levels: the first 100 puzzles of DeepMind's Boxoban `unfiltered/test/000.txt` at pinned commit 78011d8c, embedded in the binary; level N is puzzle N-1. Boxoban is Apache-2.0; the LICENSE ships at `internal/levels/LICENSE`.
- Level list (1–100; arrows or W/S select, Enter plays, `q`/Esc quits and restores the terminal) and play screen with the standard Sokoban characters and a `Level N/100  moves M  pushes P` status line.
- Moves with arrows/WASD per the Sokoban rules: a box is pushed when the square behind it is free; walls, boxes and blocked pushes do nothing and count no move.
- `u` undo (a push undone with the box, counters revert, works after solving), `r` restart, Esc back to the list; solved line `Solved in M moves, P pushes. Enter: next level`, Enter plays the next level (after 100, back to the list).
- Alternate screen, redrawn in place; a resize redraws the board.
- Headless mode: `--headless --level N --moves <l u r d letters>` prints the final board and `solved`/`not solved`; letters in either case, blocked moves do nothing.
- `--level N` starts a level directly; `--version` prints the version; bad input is a one-line error with exit code 1, never a panic.
- CI on push and PR (build, vet, test, `gofmt -l`, headless checks); a `v*` tag builds the linux amd64 binary and publishes a GitHub Release with the CHANGELOG section as notes.