# qwenban

Sokoban for the terminal: 100 puzzles from DeepMind's Boxoban set built into the binary, pushed box by box with the keyboard over SSH. Go, standard library plus `golang.org/x/term`.

## Install

From the repository root, with Go 1.27:

```sh
go build -o qwenban .
```

That is the whole install: the binary is `./qwenban`. No other programs, ROMs or input files — the levels are embedded.

## Play

```sh
./qwenban
```

The level list opens: levels 1 to 100. Arrow keys (or W/S) move the selection, Enter starts the selected level, `q` or Esc quits and leaves the terminal as it was (cursor shown, screen restored).

In a level the board is drawn with the standard Sokoban characters, one cell per square: `#` wall, `@` player, `+` player on a goal, `$` box, `*` box on a goal, `.` goal, space floor. The status line shows `Level N/100  moves M  pushes P`.

Keys in a level (the screen's legend reads `arrows/WASD move  u undo  r restart  Esc list  q quit`):

| keys | action |
| --- | --- |
| arrows or W A S D | move one square; walking into a box pushes it when the square behind it is floor or goal; a move into a wall, or a push into a wall or another box, does nothing |
| u | undo the last move, a push undone with the box |
| r | restart the level |
| Esc | back to the level list |
| q | quit |

Undo and restart keep working after the level is solved. When every box is on a goal the status line says `Solved in M moves, P pushes. Enter: next level`; Enter starts the next level (after level 100, back to the list). The screen is an alternate screen, redrawn in place; a resize redraws the board.

## Flags

- `--level N` — start level N (1–100) directly
- `--version` — print the version
- `--headless` — play without a terminal: with `--level N --moves <moves>` print the final board (the level's rows with the standard characters), last line `solved` or `not solved`, exit 0
- `--moves <moves>` — Sokoban solution letters `l u r d`, either case (upper case = a push, as solutions are usually written; the game works out pushes itself); a blocked move does nothing, as in the game

A level number outside 1–100, or an unknown flag, gives a one-line error and exit code 1, never a panic.

```sh
./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
```

prints the solved board for level 1 and ends on `solved`.

## Where the levels come from

The 100 built-in levels are the first 100 puzzles of DeepMind's Boxoban set, `unfiltered/test/000.txt` at commit `78011d8c86ad423bfb2e1005012393b4c3c24409` (the pinned URL is in REFERENCES.md), embedded as `internal/levels/levels.txt`; level N is puzzle N-1 of that file. Boxoban is from Google DeepMind and is Apache-2.0 licensed; the license ships next to the levels at `internal/levels/LICENSE`.

## Development

- `./verify.sh` — the gate: gofmt, go vet, go build, go test.
- `go test ./...` — headless-only tests (no terminal needed).
- `sh checks/m1.sh` … `sh checks/m6.sh` — one proof per ACCEPTANCE.md milestone, listed in CHECKS.md.
- CI runs on push and pull request (`.github/workflows/ci.yml`); pushing a `v*` tag builds the linux amd64 binary and publishes a GitHub Release with the CHANGELOG section as notes (`.github/workflows/release.yml`).