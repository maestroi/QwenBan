# qwenban

A Sokoban game for the terminal, in Go: 100 puzzles from DeepMind's
Boxoban set, pushed box by box with the keyboard, with undo and
restart, from the first puzzle to the last. Version 0.1.0.

## Install

### From the releases

Download the linux/amd64 `qwenban` binary from the project's GitHub
Releases (<https://github.com/maestroi/QwenBan/releases>; the first
release is v0.1.0), then make it executable and put it on your PATH:

	chmod +x qwenban
	mv qwenban ~/.local/bin/    # or anywhere on your PATH

### Build from source

Needs Go 1.27 (the game is standard library plus `golang.org/x/term`).
From a clone of this repo, at the repo root:

	go build -o qwenban .

The clone builds and runs from this alone. Check it:

	./qwenban --version
	0.1.0

(That is the real output — the release-prep session followed these
instructions in a fresh clone in a temp dir, built with the command
above and ran `./qwenban --version`; NOTES.md has the whole run.)

## Run and play

	qwenban             opens the level list (levels 1-100)
	qwenban --level N   starts level N directly (N is 1-100)

The level list — the real first screen, recorded by the first play as
`.git/openloop-evidence/ux/1216-1501-First-play-a-fresh-tester/01-start.txt`:

	qwenban - level list
	arrows/WASD move  Enter play  q quit
	   1
	   2
	   ...

Arrow keys (or W/S, A/D) move the selection — the chosen level shows in
reverse video — Enter starts it, `q` or Esc quits, leaving the terminal
exactly as it was (screen restored, cursor shown).

In a level the board is drawn with the standard Sokoban characters, one
cell per square: `#` wall, `@` player, `+` player on a goal, `$` box,
`*` box on a goal, `.` goal, space floor. Level 1, as the first play
saw it (`.../02-after-right-arrow.txt`):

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
	arrows/WASD move  u undo  r restart  Esc list  q quit

| keys | action |
| --- | --- |
| arrows / W A S D | move one square; walking into a box pushes it when the square behind it is floor or goal |
| u | undo the last move (a push is undone with the box), as many times as there are moves; keeps working after the level is solved |
| r | restart the level |
| Esc | back to the level list |
| q | quit |
| Enter | start the selected level; on the solved screen, the next level (after level 100, back to the list) |

A move into a wall, or a push into a wall or another box, does nothing
and counts no move. The counters count what you did — on level 1 the
first play pushed a box with `w` (`Level 1/100  moves 1  pushes 1`,
`.../04-after-w-pushes-box.txt`), walked once more (`moves 2  pushes
1`, `.../07-wasd-moves2-push1.txt`), pressed Down into a wall (nothing
counts, `.../03-after-down-arrow.txt`), and `u` restored board and
counters byte for byte (`.../05-after-u-undo.txt`).

When every box is on a goal the status line says `Solved in M moves, P
pushes. Enter: next level`. Level 1 solved in the recorded play
(checks/m4.sh, NOTES.md):

	Solved in 42 moves, 17 pushes. Enter: next level

`u` after solving gives `Level 1/100  moves 41  pushes 16`, the last
push again re-solves, and Enter starts `Level 2/100`.

The screen is redrawn in place (alternate screen); a terminal resized
while playing redraws the board whole (checks/m6.sh, NOTES.md).

## Headless mode

For checks without a terminal:

	qwenban --headless --level N --moves <moves>

plays the moves — Sokoban letters `l u r d`, either case, upper case
marking a push (the game works the pushes out itself) — on level N,
prints the final board (the level's rows) and, as its last line,
`solved` or `not solved`, exit code 0. A blocked move does nothing, as
in the game; a letter that is no move gives a one-line error and exit
code 1. Real output of `./qwenban --headless --level 1 --moves ll`
(both moves blocked by walls):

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
	not solved

The 42-move solution of level 1 ends `solved`, in upper and lower case
(checks/m5.sh, NOTES.md).

## Errors

A level number outside 1-100, or an unknown flag, gives a one-line
error and exit code 1, never a panic:

	./qwenban --level 101
	qwenban: level 101 out of range 1-100    (exit 1 — the first play's real output)

	./qwenban --nope
	qwenban: unknown argument "--nope"       (exit 1)

## Levels and licence

The 100 built-in levels are the first 100 puzzles of the Boxoban set by
Google DeepMind: `unfiltered/test/000.txt` at commit
`78011d8c86ad423bfb2e1005012393b4c3c24409` (REFERENCES.md). Level N is
puzzle N-1 of that file, row for row (checks/m3.sh for level 1,
checks/m5.sh for levels 50 and 100 — NOTES.md). The file and its
Apache-2.0 licence ship beside the levels in `levels/data/`
(`000.txt`, `LICENSE`); Boxoban is Apache-2.0, © Google DeepMind.

## Checking it yourself

TRY-IT.md is the guide the first play and the checks followed: every
step with its real output and the recorded screens it matches.
