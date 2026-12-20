# qwenban

A terminal Sokoban game in Go: 100 puzzles from DeepMind's Boxoban set, built
in, pushed box by box with the keyboard, with undo, restart and hints, a
solver, your own level files and progress kept between sessions. Played over
SSH in any terminal.

## Install

Option one — download a binary (linux x86_64). From the repo's
[Releases](https://github.com/maestroi/QwenBan/releases) page (published when
a `v*` tag is pushed), download `qwenban-linux-amd64.tar.gz`, then:

```sh
tar xzf qwenban-linux-amd64.tar.gz
./qwenban --version
```

Option two — build from source, with Go 1.27 or newer:

```sh
go build -o qwenban .
```

That is the whole source install: no dependencies beyond the standard library
and `golang.org/x/term` (raw terminal mode), both resolved by `go build`.

## Run

```sh
./qwenban                # opens the level list, 1-100
./qwenban --level 42     # starts level 42 directly
./qwenban --version      # prints the version
```

A level number outside 1-100, or an unknown flag, gives a one-line error and
exit code 1.

## Playing your own level files

```sh
./qwenban play levels.xsb
```

opens the level list for the levels in that file — titled by the file name,
numbered from 1 — and plays them like the built-in ones. Standard Sokoban
level files are read: `.xsb`, `.sok` and `.txt` with rows of `#` wall, `@`
player, `+` player on goal, `$` box, `*` box on goal, `.` goal, space floor;
levels separated by blank lines or by lines that are not board rows (titles,
comments starting with `;`), as in the Boxoban `; N` files. Rows may differ in
length. A file with no level, a level not closed by walls, or one whose boxes
and goals differ gives a one-line error naming the file and level, and exit
code 1.

To replay a solution on a file without a terminal, `--headless` takes the
same `--file` flag:

```sh
./qwenban --headless --file levels.xsb --level 3 --moves luLDrU
```

## Solving a level

```sh
./qwenban solve level.xsb
```

reads the level from a standard Sokoban file and prints a solution as one line
of `l u r d` letters — upper case where a box is pushed — and exit code 0;
the solution is still correct in lower case. If the level cannot be solved it
prints `no solution` and exit code 1. Hard Boxoban puzzles (the `hard` set,
see REFERENCES.md) are solved in seconds, not minutes: the solver is the
program's own A* search over pushes, with deadlock pruning.

## Keys

Level list:

| keys | action |
| --- | --- |
| up/down or W/S | move the selection |
| Enter | start the selected level |
| q or Esc | quit, leaving the terminal as it was |

In a level:

| keys | action |
| --- | --- |
| arrows or W A S D | move one square; walking into a box pushes it if the square behind is free |
| h | hint: shows the next push from the current position |
| u | undo the last move (a push is undone with the box) |
| r | restart the level |
| Esc | back to the level list |
| q | quit |

Undo and restart keep working after the level is solved. When every box is on
a goal the status line says `Solved in M moves, P pushes. Enter: next level`;
Enter starts the next level (after the last, back to the list).

## Hints

Pressing `h` solves from the current position — also after moves of your own —
and leads you to the solution push by push: the board marks the box to push
next with `H` and the status line names the push, as in
`hint: push the box at row 4, column 6 left` (rows and columns count from 1,
top left). Any move, undo or restart drops the hint. From a position that
cannot be solved any more — a wrong push, say — the status line says
`no solution from here: u undo, r restart`; undo or restart gets you back.

## Progress

The level list marks every solved level with `✓` and its best result, as in
`✓ best 63 moves`; quitting and starting `qwenban` again shows the same
marks. Progress is kept per level file in `$XDG_DATA_HOME/qwenban/` (default
`~/.local/share/qwenban/`).

## The board

The board uses the standard Sokoban characters: `#` wall, `@` player, `+`
player on goal, `$` box, `*` box on goal, `.` goal, space floor. The status
line shows `Level N/100  moves M  pushes P` (N of the played set). The screen
is redrawn in place (alternate screen), including on resize.

## Headless mode

For checks without a terminal, `--headless` plays a scripted solution and
prints the final board:

```sh
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
```

Moves are the standard Sokoban letters `l u r d`, either case (upper case
marks a push, as solutions are usually written; the game works out pushes
itself, so both cases play the same). The output is the level's rows with the
standard characters, then as the last line `solved` or `not solved`; exit code
0. A letter that is no move gives a one-line error and exit code 1. A blocked
move does nothing, as in the game.

## Levels and licence

The 100 built-in levels are puzzles 0-99 of DeepMind's Boxoban
`unfiltered/test/000.txt`
(<https://github.com/google-deepmind/boxoban-levels>, pinned commit
78011d8c86ad423bfb2e1005012393b4c3c24409), embedded in the binary. Boxoban is
Apache-2.0 licensed; its LICENSE ships next to the levels in `levels/LICENSE`.

Rules and level format follow the Sokoban Wiki
(<http://www.sokobano.de/wiki/index.php?title=Level_format>).