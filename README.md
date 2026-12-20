# qwenban

`qwenban` is a Sokoban puzzle game for your terminal, written in Go. It ships
100 puzzles from DeepMind's Boxoban set built into the binary, from level 1 to
level 100, so it needs no network or data files to play.

## Install

Build with Go 1.27 from the repository root:

```sh
go build -o qwenban .
```

This writes the `qwenban` binary in the current directory. You can also run it
without installing with `go run .`. The only non-standard dependency is
`golang.org/x/term`, fetched by `go mod download` (or automatically by `go
build`). Run `./verify.sh` to format-check, build, vet and test the code.

## Play

Start the game with no flags to open the level list:

```sh
./qwenban
```

Or jump straight into a level with `--level N`:

```sh
./qwenban --level 1
```

`./qwenban --version` prints the version, for example `qwenban 0.1.0`.

The board uses the standard Sokoban characters, one per square: `#` wall, `@`
player, `+` player on a goal, `$` box, `*` box on a goal, `.` goal, and space
for floor. The status line shows `Level N/100  moves M  pushes P` and the keys.
Walking into a box pushes it when the square behind is floor or a goal; a move
into a wall or a blocked push does nothing and counts no move.

### Keys

Level list:

- Up/Down arrows or W/S: move the selection
- Enter: start the selected level
- q or Esc: quit and restore the terminal

In a level:

- Arrow keys or WASD: move up, down, left, right (lower-case `w`/`a`/`s`/`d` also work)
- u: undo the last move, including a push, as many times as you like
- r: restart the level
- Esc: back to the level list
- q: quit
- Enter: after solving, start the next level (after level 100, back to the list)

When every box is on a goal the status line reads
`Solved in M moves, P pushes. Enter: next level`. Undo and restart keep
working on a solved level.

Quitting restores the terminal: the alternate screen is left and the cursor is
shown again. Resizing the terminal while playing redraws the board and status
line.

## Headless mode

For scripts and checks without a terminal:

```sh
./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr
```

This plays the moves on level 1 and prints the final board, one row per line,
followed by a last line `solved` or `not solved`, and exits 0. Moves are the
letters `l u r d` for left, up, right, down, in either case; upper case marks
a push in solution notation, and the game works out pushes itself. A blocked
move does nothing. An invalid move letter prints a one-line error to stderr and
exits 1. `--level` defaults to 1 and `--moves` defaults to no moves when
omitted; `--moves ""` prints the starting board.

A level number outside 1–100, an unknown flag, or `--moves` without
`--headless` prints a one-line error and exits 1.

## Levels and licence

Levels 1–100 are puzzles 0–99 of
[`unfiltered/test/000.txt`](https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt)
from Google DeepMind's
[Boxoban levels](https://github.com/google-deepmind/boxoban-levels) repository
at commit `78011d8c86ad423bfb2e1005012393b4c3c24409`. The puzzle data is
embedded in the binary from `internal/levels/000.txt`; puzzle N-1 in the file is
game level N. Each puzzle is 10 rows of 10 characters.

The Boxoban level data is distributed under the Apache-2.0 licence (Apache
License, Version 2.0). Its licence text ships with the embedded levels at
[`internal/levels/LICENSE`](internal/levels/LICENSE).

To check every built-in level against the pinned Boxoban file row for row:

```sh
sh scripts/check_levels.sh
```

## Not included

Saving progress, loading other level files, hints or a solver, sound, mouse
support, colours, and a level editor are out of scope.
