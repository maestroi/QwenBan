# qwenban

A Sokoban game for your terminal, written in Go. One hundred puzzles from
DeepMind's Boxoban set are built in; push the boxes with the keyboard, from
the first puzzle to the last. A built-in solver prints solutions
(`qwenban solve`), hints the next push while you play (`h`), plays your own
level files (`qwenban play file.xsb`) and keeps your progress.

## Install

From a release: download the `qwenban-linux-amd64` binary of the
[v0.2.0](../../releases/tag/v0.2.0) release, make it executable and run it:

```sh
chmod +x qwenban-linux-amd64
./qwenban-linux-amd64 --version    # -> 0.2.0
```

From source (Go 1.27 or newer), at the repo root:

```sh
go build -o qwenban .
./qwenban --version
# 0.2.0
```

No output from `go build` means success. The only dependency outside the
standard library is `golang.org/x/term`, fetched automatically by `go build`.

## Playing

`qwenban` with no arguments opens the level list, levels 1 to 100:

```
qwenban — Boxoban levels
>   1/100
    2/100
    3/100
    ...
arrows/W-S select   Enter play   q quit
```

Solved levels carry their best result:

```
qwenban — Boxoban levels
>   1/100 ✓ best 23 moves
    2/100
```

- arrow keys or `W`/`S` move the `>` selection, `Enter` starts the selected
  level, `q` or `Esc` quits and leaves the terminal as it was (screen
  restored, cursor shown). The list scrolls as the selection moves.

In a level the board is drawn with the standard Sokoban characters — `#`
wall, `@` player, `+` player on a goal, `$` box, `*` box on a goal, `.`
goal, space floor — with the status line `Level N/100  moves M  pushes P`
and the key hints. Level 1, before any move:

```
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

Level 1/100  moves 0  pushes 0
arrows/WASD move  h hint  u undo  r restart  Esc list  q quit
```

- arrow keys or `W A S D` move the player one square; walking into a box
  pushes it one square if the square behind it is floor or a goal. One
  `Up` on level 1 pushes a box, and the screen reads:

  ```
  #####$$###
  #####@ ###
  ##### ####

  Level 1/100  moves 1  pushes 1
  ```

  A move into a wall, or a push into a wall or another box, does nothing
  and counts no move.
- `u` undoes the last move (a push is undone with the box), as many times
  as there are moves; `r` restarts the level. Both keep working after the
  level is solved.
- `h` asks for a hint: the solver works out the position from where you
  stand, marks the box to push next on the board (reverse video) and the
  status line names the push — `hint: push the box at row 8, column 6 up`
  (rows and columns count from 1). A position that cannot be solved any
  more says `no solution from here: u undo, r restart`; `u` or `r` and a
  fresh `h` lead on.
- when every box is on a goal the status line says
  `Solved in 23 moves, 15 pushes. Enter: next level` (your own counts);
  `Enter` starts the next level (after level 100, back to the list).
- `Esc` returns to the level list, `q` quits. The board redraws in place
  when the terminal is resized.

## Command line

- `qwenban --level N` starts level N directly (1–100). `./qwenban --level 7`
  opens on `Level 7/100  moves 0  pushes 0` with the board of Boxoban
  puzzle 6:

  ```
  ##########
  #    .@###
  #$$#$$####
  #  #  ####
  #  #.#####
  #   ######
  #     ####
  #   . ####
  #. #######
  ##########
  ```

- `qwenban --version` prints the version:

  ```sh
  ./qwenban --version
  # 0.2.0        (exit 0)
  ```

- A level number outside 1–100, or an unknown flag, gives a one-line error
  and exit code 1, never a panic:

  ```sh
  ./qwenban --level 101
  # qwenban: level 101 out of range 1-100        (exit 1)
  ./qwenban --bogus
  # qwenban: flag provided but not defined: -bogus   (exit 1)
  ```

## Solving and hints

`qwenban solve FILE` reads the first level of a standard Sokoban level file
and prints a winning line of `l u r d` letters — upper case where a box is
pushed — then exits 0. A level that cannot be solved prints `no solution`
and exits 1:

```sh
printf '#####\n#@$.#\n#####\n' > /tmp/one.xsb
./qwenban solve /tmp/one.xsb
# R        (exit 0)
```

The solver is the program's own code (A* over push states with deadlock
pruning); it solves the hard Boxoban puzzles in well under a second. While
playing, `h` asks the same solver for the position you are in and marks the
box to push next — see [Playing](#playing).

## Your own level files

`qwenban play FILE` opens the level list for the levels in FILE — titled by
the file name, numbered from 1 — and plays them like the built-ins:

```sh
./qwenban play testdata/classic.xsb
```

Level files are the standard Sokoban format: `.xsb`, `.sok` and `.txt`,
rows of `# @ + $ * .` and spaces, levels separated by blank lines or by
titles and `;` comments (Boxoban `; N` headers included); rows may differ
in length. Every level must hold one player, the same number of boxes and
goals, and be closed by walls; anything else gives a one-line error naming
the file and the level, exit 1:

```sh
./qwenban solve empty.xsb
# qwenban: empty.xsb: no levels in file        (exit 1)
```

Progress is kept per level set under `$XDG_DATA_HOME/qwenban/` (default
`~/.local/share/qwenban/`): each solved level is marked `✓ best N moves`
in its file's list, and the marks survive restarts of the program. The
built-in levels keep their own progress the same way.

## Headless mode

For checks without a terminal:

```sh
qwenban --headless --level N --moves <moves>
qwenban --headless --level N --moves <moves> --file FILE   # a level file's levels
```

Moves are the standard Sokoban letters `l u r d`, either case (upper case
marks a push, as solutions are usually written; the game works out pushes
itself). The program prints the final board — the level's rows with the
standard characters — and as its last line `solved` or `not solved`, exit
code 0. A letter that is no move gives a one-line error and exit code 1. A
blocked move does nothing, as in the game. The committed level-1 solution
(`head -1 testdata/solutions.txt`) plays headless:

```sh
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
```

```
##########
###    * #
## *    *#
##   @*  #
#####    #
####   ###
#####  ###
#####  ###
##### ####
##########
solved          (exit 0)
```

A letter that is no move:

```sh
./qwenban --headless --level 1 --moves X
# qwenban: invalid move 'X' in --moves      (exit 1)
```

## Levels

The 100 built-in levels are the first 100 puzzles of DeepMind's Boxoban
`unfiltered/test/000.txt` at commit
`78011d8c86ad423bfb2e1005012393b4c3c24409`
(<https://github.com/google-deepmind/boxoban-levels>); level N is puzzle
N-1 of that file. Boxoban is Apache-2.0 licensed; its license ships in
`levels/LICENSE` next to the embedded levels in `levels/boxoban000.txt`
(both are embedded in the binary with `go:embed`).

## CI and releases

GitHub Actions runs the repo's own gate (`./verify.sh`: go build, go vet,
go test, gofmt) plus headless checks on every push and pull request.
Pushing a `v*` tag builds the linux x86_64 binary and publishes it as a
GitHub Release with the matching CHANGELOG.md section as the notes; the
tag must match the version in the manifest.
