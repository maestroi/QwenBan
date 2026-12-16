# qwenban

A Sokoban game for your terminal, written in Go. One hundred puzzles from
DeepMind's Boxoban set are built in; push the boxes with the keyboard, from
the first puzzle to the last.

## Install

From a release: download the `qwenban-linux-amd64` binary of the
[v0.1.0](../../releases/tag/v0.1.0) release, make it executable and run it.

From source (Go 1.27 or newer):

```sh
go build -o qwenban .
```

The only dependency outside the standard library is `golang.org/x/term`,
fetched automatically by `go build`.

## Playing

`qwenban` opens the level list:

- arrow keys or `W`/`S` move the selection, `Enter` starts the selected
  level, `q` or `Esc` quits and leaves the terminal as it was.

In a level the board uses the standard Sokoban characters — `#` wall,
`@` player, `+` player on a goal, `$` box, `*` box on a goal, `.` goal,
space floor — and the status line reads `Level N/100  moves M  pushes P`:

- arrow keys or `W A S D` move the player one square; walking into a box
  pushes it one square if the square behind it is free. A move into a wall,
  or a push into a wall or another box, does nothing.
- `u` undoes the last move (a push is undone with the box), as often as you
  like; `r` restarts the level. Both keep working after the level is solved.
- when every box is on a goal the status line says
  `Solved in M moves, P pushes. Enter: next level`; `Enter` starts the next
  level (after level 100, back to the list).
- `Esc` returns to the level list, `q` quits.

`qwenban --level N` starts level N directly; `qwenban --version` prints the
version.

## Headless mode

For checks without a terminal:

```sh
qwenban --headless --level N --moves <moves>
```

Moves are the standard Sokoban letters `l u r d`, either case (upper case
marks a push, as solutions are usually written; the game works out pushes
itself). The program prints the final board — the level's rows with the
standard characters — and as its last line `solved` or `not solved`, exit
code 0. A letter that is no move gives a one-line error and exit code 1. A
blocked move does nothing, as in the game.

## Levels

The 100 built-in levels are the first 100 puzzles of DeepMind's Boxoban
`unfiltered/test/000.txt` at commit
`78011d8c86ad423bfb2e1005012393b4c3c24409`
(<https://github.com/google-deepmind/boxoban-levels>). Boxoban is
Apache-2.0 licensed; its license ships in `levels/LICENSE` next to the
embedded levels in `levels/boxoban000.txt`.