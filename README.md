# qwenban

A Sokoban game for your terminal, written in Go. Play 100 puzzles over SSH:
push boxes onto goals with the keyboard, undo and restart as often as you
like, from level 1 to level 100.

## Install

### Download from Releases (linux/amd64)

The release workflow builds a linux amd64 binary for each `v*` tag and
publishes it as a GitHub Release. Download the `qwenban` asset for the
release you want, for example v0.2.0:

```sh
curl -L -o qwenban https://github.com/maestroi/QwenBan/releases/download/v0.2.0/qwenban
chmod +x qwenban
./qwenban --version
```

A release-built binary prints its tag, e.g. `qwenban v0.2.0`. Releases
are listed at <https://github.com/maestroi/QwenBan/releases>. If there
is no release yet, build from source instead.

### Build from source

Requires Go 1.27. From a clone of this repository:

```sh
go build -o qwenban .
```

That produces a `qwenban` binary in the current directory. The
first build downloads the one module dependency,
`golang.org/x/term`, from the Go module proxy; no other
dependencies are needed at run time, and the levels are built
into the binary.
A source-built binary prints `qwenban 0.2.0` for `--version`.

## Run

```sh
./qwenban              # level list, levels 1 to 100
./qwenban --level 1    # start level 1 directly (1-100)
./qwenban solve levels.xsb  # print a solution for a level file
./qwenban play levels.xsb   # play a level file interactively
./qwenban --version    # print the version
./qwenban --help       # print usage and exit 0 (also -h)
```

A level number outside 1-100, or an unknown flag, prints a one-line
error and exits with code 1, for example:

```text
qwenban: level 101 out of range 1-100
qwenban: flag provided but not defined: -bogus
```

### Level list

The level list is drawn on the alternate screen, so quitting leaves the
terminal as it was. The list scrolls to keep the selection visible.

- Arrow keys (Up / Down) or `W` / `S` — move the selection (either case).
- `Enter` — start the selected level.
- `q` or `Esc` — quit, leaving the terminal exactly as it was
  (cursor shown, screen restored).

Solved levels are marked `✓ best N moves` in the list (see
"Progress").

### In a level

The board is drawn with the standard Sokoban characters, one cell per
square:

| Character | Meaning |
|-----------|---------|
| `#` | wall |
| `@` | player |
| `+` | player on a goal |
| `$` | box |
| `*` | box on a goal |
| `.` | goal |
| space | floor |

The status line shows, for example, `Level 1/100  moves 0  pushes 0`,
followed by the help line `arrows/WASD move  u undo  r restart  Esc list  q quit  h hint`.

- Arrow keys or WASD (`W` `A` `S` `D`, either case) — move the player one
  square. Walking into a box pushes it one square if the square behind it
  is floor or a goal; a move into a wall, or a push into a wall or
  another box, does nothing and counts no move.
- `u` — undo the last move (a push is undone with the box), as many
  times as there are moves.
- `r` — restart the level, counters back to 0.
- `Esc` — back to the level list.
- `q` — quit, leaving the terminal exactly as it was.
- `h` — show a hint from the current position: the board marks
  the next box to push with `H`, and the status line names it,
  for example, on level 1, `hint: push the box at row 8, column 6 up`. If
  the position cannot be solved any more, the status line reads
  `no solution from here: u undo, r restart`. Pressing `h`
  again recomputes the hint; any move, undo or restart clears it.
- `Enter` — when every box is on a goal, the status line reads
  `Solved in M moves, P pushes. Enter: next level`; Enter starts the
  next level (after level 100, back to the level list, with the
  selection back at Level 1).

`u` and `r` keep working after a level is solved. Resizing the terminal
while playing redraws the board in place.

## Headless mode

For checks without a terminal:

```sh
./qwenban --headless --level 1 --moves ""
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
```

This plays the moves on the level, prints the final board (the level's
rows with the standard characters), and as its last line prints
`solved` or `not solved`, exiting with code 0. Moves are the standard
Sokoban letters `l u r d`, either case; upper case marks a push in
solution notation, but the game works out pushes itself, so `l` and `L`
give the same board. A move that is blocked does nothing, as in the
game. A letter that is no move gives a one-line error and exit code 1:

```text
qwenban: invalid move 'x'
```

## Solver

```sh
./qwenban solve level.xsb
```

`solve` reads the first level in a standard Sokoban file
(`.xsb`, `.sok` or `.txt`) and prints a solution as one line of
`l u r d` letters, upper case where a box is pushed, for example:

```text
R
```

Exit code is 0 when a solution is printed. If the level cannot
be solved, it prints `no solution` and exits 1. The solver is
the program's own push-based A* search (no external solver
programs or libraries); Boxoban `unfiltered` and `hard` puzzles
are solved in seconds. Solutions do not need to be optimal —
the fewest-moves solution is not required.

## Playing your own level files

```sh
./qwenban play levels.xsb
```

`play` opens a level list titled by the file name, numbered
from 1, and plays the levels like the built-in ones — same
board, keys, status line and solved flow, with the total in
`Level N/M` and `Select a level (1-M)`. Standard files hold
one or more levels as rows of `# @ + $ * .` and space; levels
are separated by blank lines or by lines that are not board
rows (titles, comments starting with `;`, including Boxoban
`; N` headers), and rows may differ in length. A file with no
level in it, a level that is not closed by walls (the player
can reach the border), or a level whose number of boxes and
goals differ gives a one-line error naming the file and level
and exit code 1, never a panic.

## Progress

Solving a level marks it in the level list with `✓` and its
best result, for example `Level 1 ✓ best 23 moves`. Progress
is kept between sessions in `$XDG_DATA_HOME/qwenban/`
(default `~/.local/share/qwenban/`), one file per level
source, so the built-in levels and each custom level file
keep their own marks.

## Levels and licence

The 100 built-in levels are puzzles 0-99 of `unfiltered/test/000.txt`
from DeepMind's
[Boxoban](https://github.com/google-deepmind/boxoban-levels),
pinned at commit
`78011d8c86ad423bfb2e1005012393b4c3c24409` (level N is puzzle N-1).
They are built into the binary under `internal/levels/data/`, shipped
with the upstream Apache-2.0 `LICENSE` next to them. The levels are
Apache-2.0, as is the licence file; this game's own code is not
covered by that licence.

## Development

```sh
./verify.sh            # gofmt, go build, go vet, go test ./...
go test ./...
```

CI (`.github/workflows/ci.yml`) runs `./verify.sh` plus the individual
`go build`, `go vet`, `go test ./...`, `gofmt -l`, headless smoke
checks and a solver smoke check (the first three puzzles of each
Boxoban set, `unfiltered` and `hard`), with the Go module and build
caches enabled, on push and pull request. Pushing a `v*` tag builds the linux/amd64 binary and publishes
a GitHub Release with the matching CHANGELOG section as notes
(`.github/workflows/release.yml`); the tag must match the version in
`main.go`, or the release fails before building.
