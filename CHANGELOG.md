# Changelog

## 0.2.0

The solver release: the program's own solver, hints, your own level files, progress.

- `qwenban solve FILE` reads the first level of a standard Sokoban file (`.xsb`/`.sok`/`.txt`,
  titles and `;` comments, ragged rows) and prints a solution as one line of `l u r d`
  letters (upper case = push), exit 0; `no solution`, exit 1 when the position cannot be
  solved. The solver is the program's own code: A* over pushes with dead-square and
  frozen-box pruning and a minimum-cost box-to-goal assignment heuristic; the hard
  Boxoban puzzles solve in well under a second each.
- Hint key `h` while playing: the board marks the box the solver would push next (`&`)
  and the status line names the push (`hint: push the box at row 8, column 6 up`); it
  works from any position; an unsolvable position says
  `no solution from here: u undo, r restart`.
- `qwenban play FILE` (and `--level N`, `--headless --moves`) plays the levels of a
  standard level file, titled by the file name and numbered from 1; a Boxoban `; N`
  file works the same.
- Progress is kept per level set in `$XDG_DATA_HOME/qwenban/` (default
  `~/.local/share/qwenban/`): the level list marks solved levels `✓` with their best
  result (`best N moves`), across sessions.
- Bad level files (no level, not closed by walls, boxes ≠ goals) give a one-line error
  naming file and level, exit 1, never a panic.
- CI additionally solves a few puzzles of each Boxoban set and replays the solutions.

## 0.1.0

First release.

- 100 built-in levels: the first 100 puzzles of DeepMind's Boxoban "unfiltered test"
  set, embedded in the binary (Apache-2.0, LICENSE beside the level data).
- Terminal game: level list, board with status line, arrows/WASD move and push,
  `u` undo, `r` restart, solved → Enter for the next level; alternate screen,
  resize redraw, terminal left as it was on quit.
- Headless playback: `qwenban --headless --level N --moves <l u r d>` prints the final
  board and `solved`/`not solved`.
- TRY-IT.md: a step-by-step guide for checking the game yourself, with the exact keys
  and real output for every step.
- CI on push and PR: `./verify.sh` (empty `gofmt -l`, go vet, go build, go test ./...)
  with a cached build, plus headless outcomes on levels 1 and 100.
- `v*` tag: the tag is checked against VERSION, the linux amd64 binary is built
  (stamped with the tag's version) and published as a GitHub Release with this
  section as notes.
