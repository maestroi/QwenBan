# qwenban

Sokoban in a person's terminal over SSH: 100 puzzles from DeepMind's Boxoban set,
pushed box by box with the keyboard, with undo and restart, from the first puzzle to
the last.

## Install

From a release (`v*` tag): download `qwenban-linux-amd64.tar.gz`, unpack it and run
`./qwenban`.

Or build from source with Go 1.27:

```sh
go build -o qwenban .
```

## Play

`qwenban` opens the level list: levels 1 to 100. Arrow keys (or W/S) move the
selection, Enter starts the selected level, `q` or Esc quits and leaves the terminal
as it was (cursor shown, screen restored). `qwenban --level N` starts level N
directly; `qwenban --version` prints the version.

In a level the board is drawn with the standard Sokoban characters, one cell per
square: `#` wall, `@` player, `+` player on goal, `$` box, `*` box on goal, `.`
goal, space floor. The status line shows `Level N/100  moves M  pushes P`.

| key | action |
| --- | --- |
| arrows / W A S D | move one square; walking into a box pushes it if the square behind it is floor or a goal |
| `u` | undo the last move (a push is undone with the box) |
| `r` | restart the level |
| Esc | back to the level list |
| `q` | quit |

A move into a wall, or a push into a wall or another box, does nothing and counts no
move. When every box is on a goal the status line says
`Solved in M moves, P pushes. Enter: next level` — Enter starts the next level (after
level 100, back to the list).

## Headless mode

For checks without a terminal:

```sh
qwenban --headless --level N --moves <moves>
```

Moves are the standard Sokoban letters `l u r d`, either case (upper case marks a
push, as solutions are usually written; the game works out pushes itself). It plays
the moves on level N, prints the final board (the level's rows with the standard
characters) and as its last line `solved` or `not solved`, exit code 0. A letter that
is no move gives a one-line error and exit code 1. A blocked move does nothing, as in
the game.

## Levels

The 100 built-in levels are the first 100 puzzles (`; 0`–`; 99`) of the Boxoban
"unfiltered test" set from DeepMind, downloaded from the pinned commit and built into
the binary:

- https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
- pinned commit: `78011d8c86ad423bfb2e1005012393b4c3c24409`

`go test` verifies every built-in level row for row against a vendored copy of that
file (`internal/levels/testdata/000.txt`). Boxoban is Apache-2.0 licensed; its
LICENSE ships beside the level data (`internal/levels/LICENSE`).