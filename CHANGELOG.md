# Changelog

## 0.2.0

The solver release: `qwenban solve` finds a solution for any standard
Sokoban level file, `h` hints the next push while playing, `qwenban play`
plays your own level files, and progress is kept between sessions.
Everything 0.1.0 did keeps working exactly as it did.

- `qwenban solve FILE` reads the first level of a standard level file
  (`.xsb`, `.sok`, `.txt`, Boxoban `; N` headers included) and prints a
  winning line of `l u r d` letters (upper case = push), exit 0; a level
  with no solution prints `no solution`, exit 1. The solver is the
  program's own code: A* over push states with simple- and freeze-deadlock
  pruning; the first ten puzzles of Boxoban `unfiltered/test/000.txt` and
  `hard/000.txt` each solve in well under a second.
- `h` while playing solves the position from where you stand: the board
  marks the box to push next (reverse video) and the status line reads
  `hint: push the box at row R, column C <dir>` (rows and columns from 1).
  A position that cannot be solved any more says
  `no solution from here: u undo, r restart`.
- `qwenban play FILE` opens the level list for a level file — titled by
  the file name, levels numbered from 1 — played like the built-ins.
- Progress: every solved level is marked `✓ best N moves` in the list,
  stored per level set under `$XDG_DATA_HOME/qwenban/` (default
  `~/.local/share/qwenban/`), and survives restarts.
- `--headless --level N --moves <letters> --file FILE` plays and reports
  on a level file's levels; the built-in headless mode is unchanged.
- Bad level files — empty, not closed by walls, boxes ≠ goals, no player —
  give a one-line error naming file and level, exit 1, never a panic.

## 0.1.0

First release — the version GOAL.md ends with; the manifest, this section
and the suggested tag all say 0.1.0. What it gives a user:

- 100 built-in levels: puzzles 0–99 of DeepMind's Boxoban
  `unfiltered/test/000.txt` (pinned commit, Apache-2.0), embedded via
  `go:embed` with the license shipped next to them (`levels/LICENSE`).
- Terminal play: level list (arrows/W-S, Enter), board with the standard
  Sokoban characters, status line `Level N/100  moves M  pushes P`,
  arrows/WASD movement with box pushing, `u` undo, `r` restart, `Esc` back
  to the list, `q` quit; alternate screen, terminal restored on quit,
  redraw on resize.
- Solved line `Solved in M moves, P pushes. Enter: next level`; Enter
  advances, after level 100 back to the list. Undo and restart keep working
  after the level is solved.
- Headless mode: `--headless --level N --moves <l,u,r,d letters>` prints
  the final board and `solved`/`not solved`; a letter that is no move gives
  a one-line error and exit code 1, a blocked move does nothing.
- `--level N` starts a level directly; `--version` prints the version; bad
  inputs give one-line errors and exit code 1, never a panic.
- CI and release plumbing: GitHub Actions runs build, vet, test, gofmt and
  headless checks on every push and pull request; pushing a `v*` tag builds
  the linux x86_64 binary and publishes it as a GitHub Release with this
  section as the notes (the tag must match the manifest version).
