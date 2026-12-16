# Changelog

## [0.2.0]

The solver goal: `qwenban solve`, the hint key, playing your own level
files, and progress that survives restarts. Everything 0.1.0 did keeps
working exactly as it did.

- `qwenban solve FILE` solves the first level of a standard Sokoban file (`.xsb`/`.sok`/`.txt`, Boxoban `; N` files included) and prints one line of `l u r d` letters, upper case for pushes; a level with no solution prints `no solution`, exit 1. The solver is the program's own A* over box placements — min-cost box-to-goal matching over box-free BFS distances, pruned with corner dead cells and recursive freeze deadlocks — standard library only. The first ten hard Boxoban puzzles each solve in seconds (checks/m14.sh: under 5 s each).
- The `h` hint key solves the current position while playing: the board marks the box the solver pushes next (`B`) and the status line reads `hint: push the box at row R, column C left` (rows and columns from 1); it works after your own moves. A position that cannot be solved any more reads `no solution from here: u undo, r restart`; any move, `u`, `r` or Esc clears the hint.
- `qwenban play FILE` plays the levels of any standard level file: the list opens titled by the file name, numbered from 1, and plays like the built-ins; solved levels advance through the file. `--headless --file FILE --level N --moves M` replays moves on file levels.
- Progress is kept: solving a level records its best result (fewest moves) in `$XDG_DATA_HOME/qwenban/progress.json` (default `~/.local/share/qwenban/`), per level source — the built-ins and every file by its absolute path; the level list marks solved levels `✓ best N moves`. Saving is best effort; a missing or broken store starts empty.
- A file with no level, a level not closed by walls, or one whose boxes and goals differ gives a one-line error naming the file and the level, exit 1, never a panic.

## [0.1.0]

First release.

- 100 levels: the first 100 Boxoban puzzles (google-deepmind/boxoban-levels, Apache-2.0), built into the binary; level N is puzzle N-1, row for row.
- Terminal play: level list (arrows/WASD to select, Enter to play), arrows/WASD to move and push boxes, `u` undo, `r` restart, `Esc` back to the list, `q` quit, alternate screen, resize redraws, terminal restored on exit.
- Solving a level says `Solved in M moves, P pushes. Enter: next level`; Enter plays the next level, after level 100 back to the list.
- `qwenban --level N` starts a level directly; `--version` prints the version; a level outside 1-100 or an unknown flag gives one error line and exit 1, never a panic.
- Headless mode: `qwenban --headless --level N --moves lU` prints the final board and `solved`/`not solved`, exit 0; a blocked move is a no-op, a letter that is no move is a one-line error.
- Linux/amd64 binary published on GitHub Releases, with this section as the release notes.
