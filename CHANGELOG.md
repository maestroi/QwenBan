# Changelog

## [0.2.0] - 2026-12-16

Solver, hints, own level files and progress.

- `qwenban solve FILE` reads the first level of a standard Sokoban file (`.xsb`/`.sok`/`.txt`; levels split by blank lines or non-board rows like titles and `;` comments) and prints one line of `l u r d` letters, upper case = push, exit 0; a position without a solution prints `no solution`, exit 1. The solver is the program's own code: push-based A* over box configurations with dead-square pruning and a minimum-cost box-to-goal matching heuristic; hard Boxoban puzzles solve in seconds.
- Hint key `h` while playing: the solver works out the current position, marks the box to push next on the board and prints `hint: push the box at row R, column C <dir>` (rows/columns from 1); after a wrong push it still names the next push when the position is solvable, and an unsolvable position says `no solution from here: u undo, r restart`. Any move, undo, restart or level change clears the hint.
- `qwenban play FILE` opens the level list for the levels of a standard Sokoban file (titled by the file name, numbered from 1) and plays them like the built-ins; Boxoban files (`; N` headers) work the same. Rows of differing length are padded to the widest row. A file with no level, a level not closed by walls, or differing box/goal counts: one-line error naming file and level, exit 1, never a panic.
- Progress between sessions: the level list marks each solved level `✓` with its best result (`best 63 moves`); stored per level source in `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`), fewest moves wins.
- `--headless --file F --level N --moves <moves>` replays moves on level N of a file; `--file` needs `--headless`.
- CI on push and PR gains the solver outcome on a few puzzles of each Boxoban set (solve + replay, all must end `solved`).

## [0.1.0] - 2026-12-16

First release of qwenban, a Sokoban game for the terminal, in Go.

- 100 built-in levels: the first 100 puzzles of DeepMind's Boxoban `unfiltered/test/000.txt` at pinned commit 78011d8c, embedded in the binary; level N is puzzle N-1. Boxoban is Apache-2.0; the LICENSE ships at `internal/levels/LICENSE`.
- Level list (1–100; arrows or W/S select, Enter plays, `q`/Esc quits and restores the terminal) with a `Levels lo–hi of 100` header tracking the visible window as the list scrolls, and a play screen with the standard Sokoban characters and a `Level N/100  moves M  pushes P` status line.
- Moves with arrows/WASD per the Sokoban rules: a box is pushed when the square behind it is free; walls, boxes and blocked pushes do nothing and count no move.
- `u` undo (a push undone with the box, counters revert, works after solving), `r` restart, Esc back to the list; solved line `Solved in M moves, P pushes. Enter: next level`, Enter plays the next level (after 100, back to the list).
- Alternate screen, redrawn in place; a resize redraws the board.
- Headless mode: `--headless --level N --moves <l u r d letters>` prints the final board and `solved`/`not solved`; letters in either case, blocked moves do nothing.
- `--level N` starts a level directly; `--version` prints the version; `--help`/`-h` print a one-screen usage (keys, flags, level range) and exit 0; bad input is a one-line error with exit code 1, never a panic.
- CI on push and PR (`./verify.sh` — gofmt, vet, build, test — plus headless checks, build cached); a `v*` tag checks it matches the version in `main.go`, builds the linux amd64 binary and publishes a GitHub Release with the CHANGELOG section as notes.