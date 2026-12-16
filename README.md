# qwenban

Sokoban for your terminal: 100 puzzles from DeepMind's Boxoban set, pushed
box by box over SSH. Go, standard library plus `golang.org/x/term`.

## Install

    go build -o qwenban .

Requires Go 1.27. Run it in any terminal:

    ./qwenban            # level list, levels 1-100
    ./qwenban --level 7  # start level 7 directly

`./qwenban --version` prints the version.

## Keys

Level list:

- arrows or W/S move the selection, Enter starts the selected level,
  `q` or Esc quits and leaves the terminal as it was.

In a level:

- arrows or W A S D move the player; walking into a box pushes it when the
  square behind it is free; walls and other boxes stop you and count no move
- `u` undo (a push is undone with its box), `r` restart — both also work
  after the level is solved
- Esc back to the list, `q` quit

The board uses the standard Sokoban characters: `#` wall, `@` player,
`+` player on goal, `$` box, `*` box on goal, `.` goal, space floor. The
status line counts moves and pushes; when every box is on a goal it says
`Solved in M moves, P pushes. Enter: next level`, and Enter starts the next
level (after level 100, back to the list).

## Headless mode

For checks without a terminal:

    ./qwenban --headless --level N --moves S

plays the moves `S` on level N and prints the final board, then `solved` or
`not solved` as the last line (exit code 0). Moves are the standard Sokoban
letters `l u r d`, either case (upper case marks a push in written
solutions; the game works out pushes itself). A letter that is not a move
gives a one-line error and exit code 1; a blocked move does nothing, as in
the game. A level number outside 1-100 or an unknown flag also gives a
one-line error and exit code 1.

## Levels

The 100 built-in levels are puzzles 0-99 of DeepMind's Boxoban set, file
`unfiltered/test/000.txt` at pinned commit
`78011d8c86ad423bfb2e1005012393b4c3c24409`, vendored verbatim as
`levels/000.txt`. Boxoban is copyright Google DeepMind and licensed
Apache-2.0; the license ships as `levels/LICENSE` next to the levels.