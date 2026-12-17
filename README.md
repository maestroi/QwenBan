# qwenban

A Sokoban game for your terminal, played over SSH: 100 puzzles from
DeepMind's Boxoban set, pushed box by box with the keyboard, with undo
and restart, from the first puzzle to the last. Written in Go, standard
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
./qwenban --version     # print the version
```

[`TRY-IT.md`](TRY-IT.md) walks through a full session with the exact
keys and the real output.

A level number outside 1–100, or an unknown flag, prints one line of
error and exits 1.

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
| u | undo the last move (a push is undone with the box) |
| r | restart the level |
| Enter | after solving: the next level (after level 100, back to the list) |
| Esc | back to the level list |
| q | quit |

Both `u` and `r` keep working after the level is solved.

The status line reads `Level N/100  moves M  pushes P`; when every box
is on a goal it reads `Solved in M moves, P pushes. Enter: next level`.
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
does nothing, as in the game.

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