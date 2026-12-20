# Changelog

## 0.2.0

The solver and the features a regular player wants.

- `qwenban solve level.xsb`: reads one level from a standard Sokoban file
  (.xsb/.sok/.txt) and prints a solution as one line of `l u r d` letters
  (upper case for pushes), exit 0; `no solution`, exit 1, when the level
  cannot be solved. The solver is the program's own A* search over pushes
  with dead-square and freeze-deadlock pruning and a min-cost box-to-goal
  matching heuristic; hard Boxoban puzzles are solved in seconds.
- Hint key `h` while playing: the board marks the box to push next and the
  status line names the push (`hint: push the box at row 4, column 6 left`);
  works from the current position after any moves; from an unsolvable
  position the status line says `no solution from here: u undo, r restart`.
- `qwenban play FILE` plays any standard level file — list titled by the file
  name, numbered from 1; Boxoban `; N` files work the same. `--headless`
  gained `--file F` to replay a solution on a file's level.
- Progress is kept between sessions, per level file, in
  `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`): the list
  marks solved levels `✓ best N moves`.
- Bad level files give one-line errors naming the file and level, exit 1,
  never a panic: no levels, not closed by walls, boxes != goals.
- CI on push/PR now also solves a puzzle of each Boxoban set (unfiltered and
  hard) and replays the solutions headless.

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