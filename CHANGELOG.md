# Changelog

## 0.2.0

The solver goal: `qwenban` can now solve, hint and play your own levels,
and keeps your progress.

- `qwenban solve FILE` reads the first level of a standard Sokoban file
  (`.xsb`, `.sok`, `.txt`) and prints a solution as one line of `l u r d`
  letters (upper case = push), exit 0; no solution prints `no solution`,
  exit 1. The solver is the program's own A* over box pushes with
  dead-square pruning and a min-cost box-to-goal matching: the first ten
  Boxoban `hard` puzzles (pinned at `internal/levels/testdata/hard000.txt`)
  each solve in milliseconds.
- `h` while playing marks the box to push next (`&` on the board) and
  names it (`hint: push the box at row 4, column 6 left`); it works from
  the current position, also after wrong pushes; an unsolvable position
  shows `no solution from here: u undo, r restart`.
- `qwenban play FILE` plays any standard level file — its list is titled
  by the file name, numbered from 1, paginated over 100 — and
  `--headless --file FILE --level N --moves <sol>` replays solutions on
  its levels.
- Progress survives restarts: a played file's list marks solved levels
  `✓` with the best result (`best 63 moves`), kept per level file in
  `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`).
- Bad files (no level, open border, box/goal mismatch, two players, over
  64×64) give a one-line error naming the file and level, exit 1, never
  a panic.
- Boards up to 64×64 (the classic 20×10 test level plays); everything
  from 0.1.0 — built-in levels, keys, undo/restart, headless output —
  unchanged; CI now also runs the solver over puzzles of both Boxoban
  sets.

## 0.1.0

First release of `qwenban`, a terminal Sokoban game in Go:

- 100 levels: puzzles 0–99 of DeepMind's Boxoban `unfiltered/test/000.txt`
  (pinned commit `78011d8c`), embedded at build time; `go test` diffs them
  row for row against the pinned file; Apache-2.0 licence shipped next to
  the levels.
- Level list (1–100) with selection by arrows/W-S, Enter to play, q/Esc to
  quit; alternate screen, terminal restored exactly on quit, redraw on
  resize.
- Board with the standard Sokoban characters (`# @ + $ * .` and space);
  status line `Level N/100  moves M  pushes P` and key hints; pushing,
  undo (`u`), restart (`r`), both working after solving; solved line
  `Solved in M moves, P pushes. Enter: next level`, Enter advances (and
  returns to the list after level 100).
- `--level N` starts a level directly; `--version` prints the version;
  bad level numbers and unknown flags give a one-line error and exit 1.
- Headless mode `--headless --level N --moves <l u r d>` for checks
  without a terminal: prints the final board and `solved`/`not solved`.
- CI on push and pull request (build, vet, test, gofmt, headless
  outcomes); `v*` tags build the linux/amd64 binary and publish a GitHub
  Release with this section as notes.