# qwenban

Sokoban in your terminal: 100 puzzles from DeepMind's Boxoban set, built
into the binary, pushed box by box with the keyboard, from the first
puzzle to the last. Go, standard library plus `golang.org/x/term`, no
other dependencies.

## Install

Build from the repo root with Go 1.27 or newer (the binary is never
committed):

    go build -o qwenban .

Or download the `qwenban` binary from a GitHub Release (pushing a `v*` tag
builds the linux amd64 binary and publishes it).

## Run

    ./qwenban              # level list: 1-100
    ./qwenban --level N    # start level N directly (N is 1-100)
    ./qwenban --version    # print the version
    ./qwenban --headless --level N --moves luRd...   # play without a terminal
    ./qwenban solve FILE   # print a solution for FILE's first level
    ./qwenban play FILE    # play the levels in FILE

There is no `--help` flag: an unknown flag — `--help` included — prints
`qwenban: unknown flag "--help"` and exits 1 (verified 2026-12-16).

On the level list, arrow keys (or W/S, also A/D) move the selection over
the grid of levels, Enter starts the selected level, `q` or Esc quits and
leaves the terminal as it was (cursor shown, screen restored). Solved
levels are marked with `✓`, and the line under the grid names the
selected level's best result (`✓ 1: best 63 moves`).

In a level the board is drawn with the standard Sokoban characters, one
cell per square: `#` wall, `@` player, `+` player on a goal, `$` box,
`*` box on a goal, `.` goal, space floor. The status line reads
`Level N/T  moves M  pushes P` (T is 100 for the built-in levels, the
file's level count for `play FILE`); the hint line reads
`arrows/WASD move  u undo  r restart  Esc list  q quit`.

### Keys in a level

| Key | Action |
| --- | --- |
| arrows / W A S D | move the player one square; walking into a box pushes it if the square behind is floor or goal |
| `h` | hint: solve from the current position, mark the box to push next and name the push in the status line |
| `u` | undo the last move (a push is undone with the box), as many times as there are moves |
| `r` | restart the level |
| Esc | back to the level list |
| `q` | quit |
| Enter | when every box is on a goal, start the next level (after level 100, back to the list) |

`u` and `r` keep working after the level is solved. When solved, the
status line reads `Solved in M moves, P pushes. Enter: next level`.

A move into a wall, or a push into a wall or another box, does nothing
and counts no move. The screen is redrawn in place on an alternate
screen, and a terminal resized while playing redraws the board.

### Hints

While playing, `h` solves the position from where you stand and marks
the box to push next in reverse video, with the status line naming the
push: `hint: push the box at row 4, column 6 left` (rows and columns
count from 1, top left). It works after any moves of your own; the mark
and the line clear on the next move. A position that can no longer be
solved says `no solution from here: u undo, r restart`.

### Progress

Solving a level records its result; the list marks solved levels with
`✓` and the line under the grid shows the best (`best 63 moves`, fewest
moves wins). Progress is kept between sessions, per level file, in
`$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`): one JSON
file per level file, the built-in levels under `builtin.json`.

## Your own level files

`qwenban play FILE` plays the levels in a standard Sokoban level file
(`.xsb`, `.sok`, `.txt`): rows of `#` wall, `@` player (on goal `+`),
`$` box (on goal `*`), `.` goal, space floor; levels are split by blank
lines or by lines that are not board rows (titles, `;` comments — a
Boxoban file works the same). Rows may differ in length; shorter ones
are padded with spaces. The list is titled by the file name and
numbers the levels from 1.

A file with no level in it, a level that is not closed by walls, or one
whose number of boxes and goals differ gives a one-line error naming
the file and the level, and exit code 1 — never a panic.

## Solver

    ./qwenban solve FILE

prints one line of the letters `l u r d` (upper case where a box is
pushed, as solutions are usually written) that solves FILE's first
level, exit code 0. A position with no solution prints `no solution`,
exit code 1. The solver is the game's own A* search over pushes — the
same code the `h` hints run. `testdata/` holds the levels the checks
solve: the Sokoban Wiki example (`wiki.xsb`), a classic two-level file
(`classic.xsb`), and the first ten puzzles of Boxoban's
`unfiltered/test/000.txt` and `hard/000.txt` (pinned commit, see
REFERENCES.md).

## Headless mode

For checks without a terminal:

    ./qwenban --headless --level N --moves <moves>

plays the moves on level N and prints the final board (the level's rows
with the standard characters), then `solved` or `not solved` as the last
line, exit code 0. Moves are the standard Sokoban letters `l u r d`,
either case (upper case marks a push, as solutions are usually written;
the game works out pushes itself). A blocked move does nothing, as in
the game. A letter that is no move gives a one-line error and exit code
1, as does a level outside 1-100 or an unknown flag — never a panic.

## Levels

Levels 1-100 are puzzles 0-99 of DeepMind's Boxoban level set,
`unfiltered/test/000.txt` at pinned commit
`78011d8c86ad423bfb2e1005012393b4c3c24409`
(https://github.com/google-deepmind/boxoban-levels), shipped in
`levels.txt` and embedded in the binary. Boxoban is Apache-2.0 licensed;
the license ships as `LICENSE.txt` next to the levels.

## Checks

`./verify.sh` runs build, vet, test and gofmt. `CHECKS.md` lists one
script per acceptance milestone (`sh checks/mN.sh`, `sh checks/g2-mN.sh`
for 0.2.0). CI (GitHub Actions) runs `./verify.sh` (go build, go vet
./..., go test ./..., empty `gofmt -l .`), the headless outcomes and the
solver outcomes on a few puzzles of each Boxoban set on every push and
pull request, on a cached build; a pushed `v*` tag builds the linux amd64
binary and publishes it as a GitHub Release with the CHANGELOG section as
notes.
