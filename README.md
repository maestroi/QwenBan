# qwenban

A Sokoban game for your terminal, written in Go. Play 100 puzzles over SSH:
push boxes onto goals with the keyboard, undo and restart as often as you
like, from level 1 to level 100.

Board characters are the standard Sokoban ones, one cell per square:

| Character | Meaning |
|-----------|---------|
| `#` | wall |
| `@` | player |
| `+` | player on a goal |
| `$` | box |
| `*` | box on a goal |
| `.` | goal |
| space | floor |

## Install

Requires Go 1.27. From a clone of this repository:

```sh
go build -o qwenban .
```

That produces a `qwenban` binary in the current directory. No other
dependencies are needed at run time; the levels are built into the binary.

## Run

```sh
./qwenban              # level list, levels 1 to 100
./qwenban --level 1    # start level 1 directly (1-100)
./qwenban --version    # print the version, e.g. "qwenban 0.1.0"
```

A level number outside 1-100, or an unknown flag, prints a one-line
error and exits with code 1.

### Level list

- Arrow keys (Up / Down) or `W` / `S` — move the selection.
- `Enter` — start the selected level.
- `q` or `Esc` — quit, leaving the terminal exactly as it was
  (cursor shown, screen restored).

### In a level

The status line shows, for example, `Level 1/100  moves 0  pushes 0`.

- Arrow keys or WASD (`W` `A` `S` `D`) — move the player one square. Walking
  into a box pushes it one square if the square behind it is floor or a
  goal; a move into a wall, or a push into a wall or another box, does
  nothing and counts no move.
- `u` — undo the last move (a push is undone with the box), as many
  times as there are moves.
- `r` — restart the level, counters back to 0.
- `Esc` — back to the level list.
- `q` — quit, leaving the terminal exactly as it was.
- `Enter` — when every box is on a goal, the status line reads
  `Solved in M moves, P pushes. Enter: next level`; Enter starts the
  next level (after level 100, back to the level list).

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
game. A letter that is no move gives a one-line error and exit code 1.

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

CI (`.github/workflows/ci.yml`) runs the same checks plus headless
smoke tests on push and pull request. Pushing a `v*` tag builds the
linux/amd64 binary and publishes a GitHub Release with the matching
CHANGELOG section as notes (`.github/workflows/release.yml`).
