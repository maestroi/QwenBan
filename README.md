# qwenban

Sokoban in a person's terminal over SSH: 100 puzzles from DeepMind's Boxoban
set built in, pushed box by box with the keyboard, with undo and restart, from
the first puzzle to the last. Go, standard library only (plus
`golang.org/x/term` for raw terminal mode).

## Install

With Go 1.27 or newer:

    go install github.com/maestroi/QwenBan@v0.1.0

or build from a clone:

    git clone https://github.com/maestroi/QwenBan.git
    cd QwenBan
    go build -o qwenban .

`qwenban --version` prints the version.

## Play

    ./qwenban            # level list: levels 1-100
    ./qwenban --level 7  # start level 7 directly

In the list, arrow keys (or W/S) move the selection, Enter starts the selected
level, `q` or Esc quits and leaves the terminal as it was.

In a level the board is drawn with the standard Sokoban characters — `#` wall,
`@` player, `+` player on a goal, `$` box, `*` box on a goal, `.` goal, space
floor — under a status line `Level N/100  moves M  pushes P`.

| Key | Action |
| --- | --- |
| arrows or W A S D | move the player one square; walking into a box pushes it when the square behind it is free |
| `u` | undo the last move (a push is undone with the box), as often as you like — also after the level is solved |
| `r` | restart the level |
| Enter | when every box is on a goal: `Solved in M moves, P pushes. Enter: next level` — start the next level (after level 100, back to the list) |
| Esc | back to the level list |
| `q` | quit |

A move into a wall, or a push into a wall or another box, does nothing and
counts no move.

## Headless mode

For checks without a terminal:

    ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR

plays the moves on level 1, prints the final board, and ends with `solved` or
`not solved` (exit code 0). Moves are the standard Sokoban letters
`l u r d`, either case — upper case marks a push, as solutions are usually
written, but the game works out pushes itself. A letter that is no move gives
a one-line error and exit code 1; a blocked move does nothing, as in the game.

A level number outside 1–100, or an unknown flag, gives a one-line error and
exit code 1.

## Where the levels come from

Levels 1–100 are puzzles 0–99 of the **Boxoban** test set by DeepMind,
downloaded from the pinned commit in [REFERENCES.md](REFERENCES.md)
(`unfiltered/test/000.txt`) and embedded in the binary; `scripts/check_levels.sh`
re-downloads the file and proves the shipped levels equal it row for row.
Boxoban is Apache-2.0 licensed; its [LICENSE](levels/LICENSE) ships next to
the levels in `levels/`.

## Development

    ./verify.sh              # gofmt, go vet, go build, go test
    go test ./...            # rules, level data, headless mode
    ./scripts/check_levels.sh        # levels vs the pinned Boxoban file
    ./scripts/headless_check.sh ./qwenban  # headless acceptance checks

CI runs build, vet, test, gofmt and the headless checks on every push and pull
request; pushing a `v*` tag builds the linux/amd64 binary and publishes a
GitHub Release with the CHANGELOG section as notes (see
`.github/workflows/`).
