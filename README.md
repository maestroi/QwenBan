# qwenban

A Sokoban game for the terminal, in Go: 100 puzzles from DeepMind's
Boxoban set, pushed box by box with the keyboard, with undo and
restart, from the first puzzle to the last.

## Install

Build from the repo root (Go 1.27; standard library plus
`golang.org/x/term`):

	go build -o qwenban .

Or download the linux/amd64 `qwenban` binary from the releases.

## Play

	qwenban             opens the level list (levels 1-100)
	qwenban --level N   starts level N directly

In a level:

| keys | action |
| --- | --- |
| arrows / W A S D | move one square; walking into a box pushes it when the square behind is free |
| u | undo the last move (a push is undone with the box) |
| r | restart the level |
| Esc | back to the level list |
| q | quit |
| Enter | start the selected level; on the solved screen, the next level |

The board uses the standard Sokoban characters (`#` wall, `@` player,
`+` player on goal, `$` box, `*` box on goal, `.` goal, space floor).
The status line reads `Level N/100  moves M  pushes P`; when every box
is on a goal it reads `Solved in M moves, P pushes. Enter: next level`.

## Headless mode

For checks without a terminal:

	qwenban --headless --level N --moves <moves>

plays the moves — Sokoban letters `l u r d`, either case, upper case
marking a push the game works out itself — on level N, prints the final
board and ends with `solved` or `not solved`. A blocked move does
nothing, as in the game; a letter that is no move gives one error line
and exit code 1.

	qwenban --version   prints the version

## Levels

The 100 built-in levels are the first 100 puzzles of the Boxoban set by
Google DeepMind: `unfiltered/test/000.txt` at commit
`78011d8c86ad423bfb2e1005012393b4c3c24409`. The file and its Apache-2.0
licence ship beside the levels in `levels/data/` (`000.txt`,
`LICENSE`); Boxoban is Apache-2.0, © Google DeepMind.