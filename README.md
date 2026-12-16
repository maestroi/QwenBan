# qwenban

Sokoban in a person's terminal over SSH: 100 puzzles from DeepMind's Boxoban set,
pushed box by box with the keyboard, with undo and restart, from the first puzzle to
the last.

## Install

From a release: every `v*` tag publishes a GitHub Release with `qwenban-linux-amd64.tar.gz`
(the binary stamped with the tag's version). Download it, unpack and run:

```sh
tar -xzf qwenban-linux-amd64.tar.gz
./qwenban --version   # prints the tag's version, e.g. 0.1.0
```

Or build from source with Go 1.27 (`go version` → `go1.27.0 linux/amd64`):

```sh
go build -o qwenban .
./qwenban --version   # prints dev; the version is stamped at release build time
```

## Run

`./qwenban` opens the level list — levels 1 to 100 (real output, elided):

```
qwenban - Boxoban levels 1-100

>   1
    2
    3
    ...
   36

Enter play   arrows/W/S move   q quit
```

Arrow keys (or W/S) move the selection, Enter starts the selected level, `q` or Esc
quits and leaves the terminal as it was (cursor shown, screen restored).
`./qwenban --level N` starts level N directly; `./qwenban --version` prints the
version. The screen is redrawn in place (alternate screen, no scroll); a terminal
resized while playing redraws the board.

## Play a level

In a level the board is drawn with the standard Sokoban characters, one cell per
square: `#` wall, `@` player, `+` player on a goal, `$` box, `*` box on a goal, `.`
goal, space floor. The status line shows `Level N/100  moves M  pushes P` and the
legend line lists the keys:

| key | action |
| --- | --- |
| arrows / W A S D | move one square; walking into a box pushes it one square if the square behind it is floor or a goal |
| `u` | undo the last move (a push is undone with the box), as many times as there are moves — also after the level is solved |
| `r` | restart the level — also after the level is solved |
| Enter | on the list: start the selected level; when solved: next level (after level 100, back to the list) |
| Esc | back to the level list |
| `q` | quit, terminal left as it was |

Level 1 from the list (real output):

```
Level 1/100  moves 0  pushes 0

##########
###    . #
## .   $.#
##    .$ #
#####    #
####   ###
##### $###
#####$ ###
#####@####
##########

arrows/WASD move  u undo  r restart  Esc list  q quit
```

A move into a wall, or a push into a wall or another box, does nothing and counts no
move. When every box is on a goal the status line says
`Solved in M moves, P pushes. Enter: next level` — level 1 solved with its 23-move
solution `UUUUdddrUUUURdrUlULLLdR` reads:

```
Solved in 23 moves, 15 pushes. Enter: next level
```

## Bad input

A level number outside 1–100, or an unknown flag (there is no `--help`), gives a
one-line error and exit code 1, never a panic (real output):

```sh
$ ./qwenban --level 0
qwenban: level 0 out of range 1-100
$ echo $?
1
$ ./qwenban --nope
qwenban: unknown flag "--nope"
$ ./qwenban --headless
qwenban: --headless and --moves need --level N
```

## Headless mode

For checks without a terminal:

```sh
./qwenban --headless --level N --moves <moves>
```

Moves are the standard Sokoban letters `l u r d`, either case (upper case marks a
push, as solutions are usually written; the game works out pushes itself). It plays
the moves on level N, prints the final board (the level's rows with the standard
characters) and as its last line `solved` or `not solved`, exit code 0. A blocked
move does nothing, as in the game; a letter that is no move gives a one-line error
and exit code 1. Real output:

```sh
$ ./qwenban --headless --level 1 --moves u
##########
###    . #
## .   $.#
##    .$ #
#####    #
####   ###
#####$$###
#####@ ###
##### ####
##########
not solved
$ echo $?
0
$ ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n 1
solved
$ ./qwenban --headless --level 1 --moves x
qwenban: not a move: 'x' at position 1
```

## Levels

The 100 built-in levels are the first 100 puzzles (`; 0`–`; 99`) of the Boxoban
"unfiltered test" set from DeepMind, downloaded from the pinned commit and built into
the binary:

- https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
- pinned commit: `78011d8c86ad423bfb2e1005012393b4c3c24409`

`go test` verifies every built-in level row for row against a vendored copy of that
file (`internal/levels/testdata/000.txt`). Boxoban is Apache-2.0 licensed; its
LICENSE ships beside the level data (`internal/levels/LICENSE`).

## Check it yourself

[TRY-IT.md](TRY-IT.md) walks a person through every promise of the game — playing
level 1 to solved, the level fidelity test, headless mode, quitting and resize —
with the exact keys and real output for each step.
