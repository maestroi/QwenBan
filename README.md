# qwenban

A Sokoban game for your terminal, played over SSH: 100 puzzles from
DeepMind's Boxoban set, pushed box by box with the keyboard, with undo,
restart and hints, a solver for standard level files, your own level
files and progress kept between sessions. Written in Go, standard
library plus `golang.org/x/term`.

## Install

Pick one.

**Download a release** (linux x86_64): every `v*` tag publishes the
binary `qwenban-linux-amd64` as a GitHub Release. Download it, make it
executable and run it:

```sh
chmod +x qwenban-linux-amd64
./qwenban-linux-amd64
```

**Build from source.** Needs Go 1.27 or newer. Build at the repo root:

```sh
go build -o qwenban .
```

That is the whole install — the binary has the levels embedded in it.

## Run

```sh
./qwenban               # the level list: levels 1 to 100
./qwenban --level 42    # start level 42 directly
./qwenban solve FILE    # solve the first level of a Sokoban file
./qwenban play FILE     # play the levels of a Sokoban file
./qwenban --version     # print the version
```

[`TRY-IT.md`](TRY-IT.md) walks through a full session with the exact
keys and the real output.

A level number outside 1–100, or an unknown flag, prints one line of
error and exits 1. So does a level file with no level in it, a level
that is not closed by walls, or one whose number of boxes and goals
differ: the error names the file and the level (`qwenban: file.xsb:
level 1: 1 boxes, 2 goals`), from both `solve` and `play`, and never a
panic.

### Keys

Level list:

| key | action |
| --- | --- |
| arrows or W/S | move the selection |
| Enter | start the selected level |
| q or Esc | quit (the terminal is left exactly as it was) |

In a level:

| key | action |
| --- | --- |
| arrows or W A S D | move one square; walking into a box pushes it when the square behind is free |
| h | hint: mark the box to push next on the board (`H`) and name the push in the status line |
| u | undo the last move (a push is undone with the box) |
| r | restart the level |
| Enter | after solving: the next level (after level 100, back to the list) |
| Esc | back to the level list |
| q | quit |

Both `u` and `r` keep working after the level is solved.

The status line reads `Level N/100  moves M  pushes P`; when every box
is on a goal it reads `Solved in M moves, P pushes. Enter: next level`.
The hint key replaces it with `hint: push the box at row R, column C
<dir>` (rows and columns from 1, top left) and marks that box `H` on
the board; when the position cannot be solved any more it reads
`no solution from here: u undo, r restart`. Any move, undo or restart
clears the hint.
The board uses the standard Sokoban characters: `#` wall, `@` player,
`+` player on a goal, `$` box, `*` box on a goal, `.` goal, space floor.
The level list scrolls as the selection moves (about 15 levels fit in a
40-row terminal), and resizing the terminal while playing redraws the
board and the status line in place. If you downloaded a release, run
`./qwenban-linux-amd64` where these say `./qwenban`.

## Headless mode

For checks without a terminal:

```sh
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
```

plays the moves on level N, prints the final board (the level's rows
with the standard characters) and, as its last line, `solved` or
`not solved`; exit code 0. Moves are the standard Sokoban letters
`l u r d`, in either case (upper case marks a push, as solutions are
usually written; the game works out pushes itself). A letter that is no
move gives one line of error and exit code 1. A move that is blocked
does nothing, as in the game. `--file FILE` plays the moves on level N
of a level file instead of the built-in set.

## Solver

```sh
./qwenban solve testdata/hard-p0.xsb
```

reads the first level of a standard Sokoban file (`.xsb`, `.sok`,
`.txt`: rows of `#` wall, `@` player, `+` player on goal, `$` box,
`*` box on goal, `.` goal and space; levels separated by blank lines
or by lines that are not board rows, like titles and `;` comments) and
prints one solution line of `l u r d` letters, upper case where a box
is pushed; exit code 0. When the level cannot be solved it prints
`no solution` and exits 1. The search is the program's own — A* over
box positions, guided by a minimum-cost matching heuristic and pruned
with deadlock tests. The first ten puzzles of both Boxoban sets ship
as fixtures, [`testdata/unfiltered-p*.xsb`](testdata) and
[`testdata/hard-p*.xsb`](testdata) (Apache-2.0, like the levels): each
solves in well under a second, the hardest of the ten in 0.06s.

## Your own level files

```sh
./qwenban play levels.xsb
```

opens the level list for the levels in that file — titled by the file
name (`qwenban — levels.xsb levels 1-N`), numbered from 1 — and plays
them like the built-ins, with hints and progress. To replay a solution
on a file level without a terminal:

```sh
./qwenban --headless --file levels.xsb --level 1 --moves "$(./qwenban solve levels.xsb)"
```

## Progress

The level list marks every solved level with `✓` and its best result
(`✓  best 23 moves`); the marks survive restarting the program.
Progress lives in `$XDG_DATA_HOME/qwenban/` (default
`~/.local/share/qwenban/`), one file per level source: the built-in
set (`boxoban000.json`) and each level file (its base name plus a
short hash of its path, so same-named files in different directories
keep separate progress).

## The levels

The 100 built-in levels are puzzles 0–99 of DeepMind's Boxoban test
set, `unfiltered/test/000.txt` at commit
`78011d8c86ad423bfb2e1005012393b4c3c24409`
(https://github.com/google-deepmind/boxoban-levels), downloaded and
embedded in the binary. Each puzzle is a 10×10 board with four boxes
and four goals.

Boxoban is Apache-2.0 licensed; its LICENSE ships next to the levels in
[`levels/LICENSE`](levels/LICENSE), and the levels themselves in
[`levels/boxoban000.txt`](levels/boxoban000.txt).