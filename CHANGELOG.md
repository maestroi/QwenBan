# Changelog

## 0.2.0 - 2026-12-16

Solver, hints, own level files and kept progress.

- `qwenban solve FILE` prints a solution for the file's first level,
  one line of `l u r d` (upper case = push), exit 0; `no solution` and
  exit 1 when the position is stuck. The solver is the game's own A*
  search over pushes (dead squares, freeze detection, assignment
  heuristic) — the same code `h` hints run.
- Hint key `h`: solves from the current position, marks the box to push
  next in reverse video, status line `hint: push the box at row R,
  column C <direction>` (1-based); a stuck position says
  `no solution from here: u undo, r restart`.
- `qwenban play FILE` plays any standard Sokoban level file (`.xsb`,
  `.sok`, `.txt`; levels split by blank lines or title/`;` lines, ragged
  rows padded): the list is titled by the file name, numbered from 1,
  played like the built-in levels. A file with no level, a level not
  closed by walls, or mismatched box/goal counts gives a one-line error
  naming file and level, exit 1, never a panic.
- Progress kept between sessions, per level file, in
  `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`): the
  list marks solved levels with `✓` and shows the best (`best N moves`).
- `testdata/`: the Wiki example, a classic two-level file, and the first
  ten puzzles of Boxoban `unfiltered/test/000.txt` and `hard/000.txt`
  (pinned commit); CI gains the solver outcomes on a few puzzles of each
  set.

## 0.1.0 - 2026-12-16

First release of `qwenban`, a Sokoban game in the terminal.

- 100 built-in levels: puzzles 0-99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (pinned commit, Apache-2.0, LICENSE.txt
  shipped next to the levels), embedded in the binary.
- Level list (1-100 on a 10x10 grid): arrows/WASD move the selection,
  Enter starts, `q`/Esc quits and restores the terminal exactly.
- Play screen: standard Sokoban characters, status line
  `Level N/100  moves M  pushes P`, arrows/WASD move, `u` undo (a push is
  undone with the box), `r` restart, Esc to the list, both keep working
  after solving; when solved, `Solved in M moves, P pushes. Enter: next
  level` and Enter starts the next level (after 100, back to the list).
- Blocked moves (into a wall, or a push into a wall/box) do nothing and
  count no move. Alternate screen, redrawn in place; resize redraws.
- `--level N` starts a level directly; `--version` prints the version.
- Headless mode for checks without a terminal: `--headless --level N
  --moves luRd...` prints the final board and `solved`/`not solved`,
  exit 0; bad letter/level/flag gives a one-line error and exit 1, never
  a panic.
- CI on push/PR (build, vet, test, gofmt, headless outcomes); a `v*` tag
  builds the linux amd64 binary and publishes a GitHub Release with this
  section as notes.
