# qwenban

A Sokoban game for the terminal, in Go: 100 puzzles from DeepMind's
Boxoban set, pushed box by box with the keyboard, with undo and
restart, from the first puzzle to the last. It also solves levels,
hints your next push, plays any standard level file, and keeps your
progress. Version 0.2.0.

## Install

### From the releases

Download the linux/amd64 `qwenban` binary from the project's GitHub
Releases (<https://github.com/maestroi/QwenBan/releases>; the latest
release is v0.2.0), then make it executable and put it on your PATH:

	chmod +x qwenban
	mv qwenban ~/.local/bin/    # or anywhere on your PATH

### Build from source

Needs Go 1.27 (the game is standard library plus `golang.org/x/term`).
From a clone of this repo, at the repo root:

	go build -o qwenban .

The clone builds and runs from this alone. Check it:

	./qwenban --version
	0.2.0

(That is the real output — a fresh clone of this repo in a temp dir
built with the command above and ran `./qwenban --version`, 2026-12-16;
NOTES.md has the whole run.)

## Run and play

	qwenban               opens the level list (levels 1-100)
	qwenban --level N     starts level N directly (N is 1-100)
	qwenban solve FILE    solves the first level of a level file
	qwenban play FILE     plays the levels of a level file

The level list — the real first screen, recorded by the first play as
`.git/openloop-evidence/ux/1216-1501-First-play-a-fresh-tester/01-start.txt`:

	qwenban - level list
	arrows/WASD move  Enter play  q quit
	   1
	   2
	   ...

Arrow keys (or w/s, a/d — lowercase) move the selection — the chosen
level shows in reverse video — Enter starts it, `q` or Esc quits,
leaving the terminal exactly as it was (screen restored, cursor shown).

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
| arrows / w a s d | move one square (lowercase only — an uppercase letter does nothing, the first play found); walking into a box pushes it when the square behind it is floor or goal |
| h | hint: solve the position and mark the box the solver pushes next |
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

The game runs on the alternate screen and restores the terminal on
exit — screen as it was, cursor shown (checks/m2.sh, m6.sh, NOTES.md).
Every key press clears the screen and redraws it whole, so over a slow
link the screen can flicker (the first play's raw capture of `ddq`
holds one clear per key: three `\e[2J` for entry and two presses,
NOTES.md); a terminal resized while playing redraws the board whole
(checks/m6.sh).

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

## Solving levels

`qwenban solve FILE` reads the first level of a standard Sokoban level
file and prints the solution as one line of `l u r d` letters, upper
case for pushes, exit code 0:

	./qwenban solve t.xsb     # t.xsb holds the Wiki example
	R

A level with no solution prints `no solution` and exits 1. The solver
is the program's own A* search over box placements — guided by a
min-cost box-to-goal matching, pruned with corner and freeze
deadlocks — standard library only; the first ten hard Boxoban puzzles
each solve in seconds (checks/m14.sh: under 5 s each, NOTES.md).

## Hints

While playing, `h` solves the current position: the board marks the box
the solver pushes next (`B` in its place) and the status line names the
push — rows and columns count from 1, top left. The first play pressed
`h` on built-in level 2 (`.git/openloop-evidence/ux/1216-1618-First-play-a-fresh-tester/06-after-h.txt`):

	hint: push the box at row 3, column 3 right

It works from your own moves, and a position that cannot be solved any
more says:

	no solution from here: u undo, r restart

Any move, `u`, `r` or Esc clears the hint (checks/m10.sh: after `u`,
`h` hints again).

## Playing your own level files

`qwenban play FILE` opens the level list for the levels of any standard
level file — `.xsb`, `.sok`, `.txt`, Boxoban `; N` files included —
titled by the file name and numbered from 1; levels play like the
built-ins, and solved levels advance through the file:

	qwenban play levels.xsb

Rows may differ in length (they pad to a rectangle); levels are
separated by blank lines or by lines that are not board rows (titles,
`;` comments). `--headless --file FILE --level N --moves M` replays
moves on file levels the same way the built-in headless mode does.

## Progress

Solving a level records its best result — the fewest moves it took —
and the level list marks every solved level. The first play's list,
after an earlier session had solved level 1 (`.git/openloop-evidence/ux/1216-1618-First-play-a-fresh-tester/01-start.txt`):

	   1 ✓ best 42 moves

Progress lives in `$XDG_DATA_HOME/qwenban/progress.json` (default
`~/.local/share/qwenban/progress.json`), per level source: the
built-ins and every level file by its absolute path. Quitting and
starting `qwenban` again shows the same marks (checks/m12.sh). Saving
is best effort: a missing or broken store simply starts empty.

## Errors

A level number outside 1-100, or an unknown flag, gives a one-line
error and exit code 1, never a panic:

	./qwenban --level 101
	qwenban: level 101 out of range 1-100    (exit 1 — the first play's real output)

	./qwenban --nope
	qwenban: unknown argument "--nope"       (exit 1)

A level file with no level, a level not closed by walls, or one whose
boxes and goals differ gives a one-line error naming the file and the
level, exit 1, never a panic (checks/m13.sh):

	./qwenban solve e2.xsb
	qwenban: e2.xsb: level 1: not closed by walls    (exit 1)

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
step with its real output and the recorded screens it matches
(`.git/openloop-evidence/ux/1216-1618-.../01–20`), walking GOAL.md's
four "Success looks like" outcomes and ending with how to quit.
