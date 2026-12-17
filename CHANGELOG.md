# Changelog

## [0.2.0] - 2026-12-17

Solver, hints, own level files and progress — the game keeps every
0.1.0 behaviour.

- `qwenban solve FILE`: the first level of a standard Sokoban file
  (`.xsb`/`.sok`/`.txt`) printed as one line of `l u r d` letters
  (upper case = push), exit 0; `no solution` and exit 1 when the level
  cannot be solved. The search is the program's own — A* over box
  positions with a minimum-cost matching heuristic and deadlock
  pruning; the first ten puzzles of both Boxoban sets (the committed
  `testdata/unfiltered-p*.xsb` and `testdata/hard-p*.xsb`) each solve
  in well under a second.
- Hint key `h` in play: the board marks the box to push next (`H`) and
  the status line names the push (`hint: push the box at row R, column
  C <dir>`, counted from 1); it works from the current position, also
  after a wrong push; a dead position says
  `no solution from here: u undo, r restart`.
- `qwenban play FILE`: the level list for one file's levels, titled by
  the file name (`qwenban — FILE levels 1-N`), numbered from 1, played
  like the built-ins; `qwenban --headless --file FILE --level N
  --moves ...` replays a solution on a file level.
- Progress: the level list marks solved levels `✓` with `best N moves`,
  kept per level source under `$XDG_DATA_HOME/qwenban/` (default
  `~/.local/share/qwenban/`).
- Bad level files (no level in it, a level not closed by walls, box and
  goal counts differing) give a one-line error naming file and level,
  exit 1, no panic, from both `solve` and `play`.
- CI solves two puzzles of each Boxoban set and replays each solution;
  the milestones are proven by `checks/g2m1.sh`…`g2m8.sh`.
- Version 0.2.0.

## [0.1.0] - 2026-12-17

First release of `qwenban`, a Sokoban game for the terminal.

- Install: download the linux amd64 binary `qwenban-linux-amd64` from
  GitHub Releases (every `v*` tag publishes one, with this section as
  the release notes), or build from source with Go 1.27+.
- 100 built-in levels: puzzles 0–99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (commit 78011d8), embedded in the binary;
  the Apache-2.0 LICENSE ships next to them in `levels/`.
- Level list (levels 1–100, arrows/W-S, Enter to start, q/Esc to quit),
  board drawn with the standard Sokoban characters, status line
  `Level N/100  moves M  pushes P`, solved line
  `Solved in M moves, P pushes. Enter: next level`.
- Moves with arrows or WASD, `u` undo (box comes back with the push),
  `r` restart, Esc back to the list, q quits; the terminal is restored
  exactly on exit and the board redraws on resize.
- `qwenban --level N` starts level N directly; `qwenban --version`
  prints the version.
- Headless mode for checks without a terminal:
  `qwenban --headless --level N --moves <letters>` prints the final
  board and `solved`/`not solved`; move letters are `l u r d`, either
  case.
- Bad level numbers, unknown flags and bad move letters give a one-line
  error and exit code 1.