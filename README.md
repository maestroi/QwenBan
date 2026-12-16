# qwenban

Sokoban in a person's terminal over SSH: 100 puzzles from DeepMind's Boxoban set,
pushed box by box with the keyboard, with undo, restart, hints, your own level files,
a built-in solver, and progress kept between sessions — from the first puzzle to the
last.

## Install

From a release: every `v*` tag publishes a GitHub Release with `qwenban-linux-amd64.tar.gz`
(the binary stamped with the tag's version). Download it, unpack and run:

```sh
tar -xzf qwenban-linux-amd64.tar.gz
./qwenban --version   # prints the tag's version, e.g. 0.2.0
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
| `h` | hint: the board marks (`&`) the box the solver would push next, the status line names the push |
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

arrows/WASD move  h hint  u undo  r restart  Esc list  q quit
```

A move into a wall, or a push into a wall or another box, does nothing and counts no
move. When every box is on a goal the status line says
`Solved in M moves, P pushes. Enter: next level` — level 1 solved with its 23-move
solution `UUUUdddrUUUURdrUlULLLdR` reads:

```
Solved in 23 moves, 15 pushes. Enter: next level
```

## Hints

Stuck? Press `h`. The built-in solver works out the rest of the level from the current
position: the board marks the box it would push next with `&`, and the status line names
the push — level 1 from the start (real output, board elided):

```
hint: push the box at row 8, column 6 up

##########
###    . #
## .   $.#
##    .$ #
#####    #
####   ###
##### $###
####& ###
#####@####
##########
```

(rows and columns count from 1, top left). Following the hints solves the level; after
a wrong push `h` still leads to a solution if one exists. The hint clears on the next
move. When the position cannot be solved any more — a box pushed into a corner, say —
the status line says:

```
no solution from here: u undo, r restart
```

## Solve a level

`qwenban solve FILE` reads the first level of a standard Sokoban file (`.xsb`, `.sok`,
`.txt`; titles, `;` comments and blank-line splits, ragged rows padded) and prints a
solution as one line of `l u r d` letters — upper case where a box is pushed — exit
code 0. A position with no solution prints `no solution` and exits 1. Real output:

```sh
$ printf '#####\n#@$.#\n#####\n' > wiki.xsb
$ ./qwenban solve wiki.xsb
R
$ echo $?
0
$ printf '######\n#$   #\n#@  .#\n######\n' > dead.xsb
$ ./qwenban solve dead.xsb
no solution
$ echo $?
1
```

The solver is the program's own code (an A* search over pushes — no external solver
programs or libraries); the hard Boxoban puzzles solve in milliseconds:

```sh
$ awk '/^; /{next} $0==""{exit} {print}' internal/levels/testdata/hard-000.txt > hard0.xsb
$ time ./qwenban solve hard0.xsb
UUddLLrruuLrddlluUruuruulDDrDDllddrrUUUUluurDldDrdddlluuRuuurD
real	0m0.005s
```

## Your own level files

`qwenban play FILE` opens the level list for the levels in that file — titled by the
file name, numbered from 1 — and plays them like the built-ins (Enter starts, arrows
and WASD move, `u` undo, `r` restart, `h` hint, Esc list, `q` quit). A Boxoban file
with `; N` headers works the same. `--level N`, `--headless --moves` and `--version`
take the same file. Real output (the title line and the status line):

```
qwenban - wiki.xsb

>   1

Enter play   arrows/W/S move   q quit
```

```
Level 1/1  moves 0  pushes 0
```

## Progress

The level list marks every solved level with `✓` and its best result — fewest moves,
then fewest pushes — and the marks survive a restart:

```
>   1  ✓ best 23 moves
    2
    3
```

Progress lives in `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`), one
JSON file per level set (the built-ins: `builtin.json`; a file: its path's hash). A
missing or unreadable file simply means nothing solved yet; an unwritable one keeps the
game playing without marks.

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

A bad level file gives one line naming file and level, exit code 1, never a panic
(real output):

```sh
$ : > empty.xsb
$ ./qwenban solve empty.xsb
qwenban: empty.xsb: no levels in file
$ printf '#####\n#@$. \n#####\n' > open.xsb
$ ./qwenban play open.xsb
qwenban: open.xsb: level 1: not closed by walls
$ printf '######\n#@ $ #\n#    #\n######\n' > mismatch.xsb
$ ./qwenban solve mismatch.xsb
qwenban: mismatch.xsb: level 1: 1 boxes, 0 goals
```

## Headless mode

For checks without a terminal:

```sh
./qwenban --headless --level N --moves <moves>
./qwenban play FILE --level N --headless --moves <moves>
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

[TRY-IT.md](TRY-IT.md) walks a person through every promise of this goal — playing
level 1 to solved and undoing it, the solver on both Boxoban sets, the hint key,
your own level files and the progress marks that survive a restart — with the exact
keys and real output for each step.
