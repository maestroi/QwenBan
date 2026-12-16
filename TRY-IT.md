# TRY-IT.md — check qwenban 0.2.0 yourself

This is the guide a person follows to check this goal (GOAL.md)
themselves. Every step below is something the play tests and checks
actually ran: the real output is quoted from NOTES.md, and the screens
it should match are named from
`.git/openloop-evidence/ux/1216-1501-First-play-a-fresh-tester/` (the
first play, recorded as 01–10). Sections 1–6 walk GOAL.md's four
"Success looks like" outcomes of the 0.1.0 game, in order; section 7
walks the 0.2.0 goal: solver, hints, own files, progress.

## What to install or build

- Go 1.27 to build from source — or the linux/amd64 v0.2.0 binary from
  the GitHub Releases, once the release is out (README.md, Install).
- Build and check it:

	git clone <this repo> && cd qwenban
	go build -o qwenban .
	./qwenban --version

You should see, on one line:

	0.2.0

(Real output: `./qwenban --version` prints `0.2.0` — m15 in NOTES.md,
and the solver session rebuilt in a fresh clone in a temp dir, NOTES.md.)

## 1. The level list opens (first play, m2)

	Type:

	./qwenban

You should see the level list, levels 1 to 100, level 1 selected (the
selection shows in reverse video in a real terminal; the text captures
do not show it):

	qwenban - level list
	arrows/WASD move  Enter play  q quit
	   1
	   2
	   ...

This matches `.git/openloop-evidence/ux/1216-1501-First-play-a-fresh-tester/01-start.txt`.
Move the selection with the arrow keys or W/S (m2: Down selected
level 2, and a tall window shows levels 1 and 100 both).

## 2. Success 1 — play level 1 from the list to solved, undo, push again

From the list with level 1 selected, press Enter. You should see the
board of Boxoban puzzle 0 and the status line:

	Level 1/100  moves 0  pushes 0

(the board matches `.../02-after-right-arrow.txt`).

1. Press Up. The box above you is pushed: the status becomes
   `Level 1/100  moves 1  pushes 1` and row 7 reads `#####$$###` —
   matches `.../04-after-w-pushes-box.txt` (the first play pressed `w`,
   the same move; m3 drove the same push with Up).
2. Press Down (or Right): a wall — nothing changes, the counters stay
   (m3: "Left into the wall counts nothing";
   `.../03-after-down-arrow.txt` shows the no-op).
3. Press `u`: board and counters are restored to `moves 0  pushes 0` —
   matches `.../05-after-u-undo.txt` (m4: byte-identical).
4. Press `r`: back to the start — matches `.../06-after-r-restart.txt`
   (m4).
5. Now solve level 1: press the 42 arrow keys checks/m4.sh actually
   pressed (the same solution as letters is below):

	Up Up Up Up Up Up Left Up Right Right Left Down Down Down Down Down Down Right Up Up Up Right Right Up Up Left Left Left Left Right Down Down Right Right Up Down Left Left Up Up Right Right

   You should see the solved line — the real output of m4
   (`play: 62 steps passed` + `m4: ok`, NOTES.md):

	Solved in 42 moves, 17 pushes. Enter: next level

6. Press `u` (undo keeps working after solving): the status becomes
   `Level 1/100  moves 41  pushes 16` (m4, real output).
7. Press Right — the last push again — and you see the solved line
   again (m4).
8. Press Enter: `Level 2/100  moves 0  pushes 0` — the next level
   starts (m4). After level 100, Enter goes back to the list (covered
   by the `advance` unit test, NOTES.md).

The counters match the moves you made: walking adds moves, pushing adds
a move and a push, walls add nothing (m3; `.../07-wasd-moves2-push1.txt`
shows `moves 2  pushes 1` after a push and a walk).

## 3. Success 2 — every level is the Boxoban level it claims to be

Compare level 1's board (step 2) with the first puzzle of
`levels/data/000.txt`, the 10 rows after the `; 0` header: row for row.
That is exactly what checks/m3.sh did (`play: 23 steps passed` +
`m3: ok`, NOTES.md).

To have the machine check levels 1, 50 and 100 against the committed
file (no terminal needed — this check runs plain commands):

	sh checks/m5.sh

You should see, ending:

	m5: ok

(Real output: `m5: ok`, NOTES.md — level 50 and 100 boards equal
puzzles 49 and 99; the Apache-2.0 `LICENSE` ships beside `000.txt` in
`levels/data/`.)

## 4. Success 3 — headless mode, no terminal needed

Play moves without a terminal; the final board prints, then `solved` or
`not solved` as the last line, exit code 0:

	./qwenban --headless --level 1 --moves ll
	echo $?

You should see the 10 board rows of puzzle 0 (quoted in README.md,
Headless mode) and then:

	not solved
	0

(Real output: m5 — 11 lines, last `not solved`, exit 0; both moves
blocked by walls, so the board is the untouched puzzle 0; the first
play ran the same command.)

The 42-move solution of level 1 solves it, in upper and lower case
(m5 tested both):

	./qwenban --headless --level 1 --moves UUUUUUlurrlddddddrUUUrruullllrddrrUdlluurr

Last line: `solved`, exit 0 (m5, real output; the same letters in lower
case also print `solved`). A blocked move does nothing, as in the game
(m5: the board after `ll` equals the untouched board).

A letter that is no move gives a one-line error and exit code 1, never
a panic:

	./qwenban --headless --level 1 --moves X
	echo $?

You should see one line — `qwenban: not a move: 'x'` (the first play's
real output for `--moves x`) — then `1` (m5: one line, exit 1, no
panic).

## 5. Success 4 — the terminal stays healthy

- Resize the terminal window while playing (drag it, or change the
  window size over SSH): the board, status and hint lines redraw whole.
  checks/m6.sh drove tmux from 80x24 to 100x40 mid-level: `m6: ok`
  (NOTES.md).
- Press `q` in a level: you are back at the shell, on the screen as it
  was before the game — the alternate screen is left, the cursor shown.
  m2 compares the screen after q with the pre-run screen (it contains
  it contiguously); m6 found the pre-run filler text back and
  `game exited rc=0` (NOTES.md). Pressing `Esc` in a level returns to
  the list instead (`.../08-esc-back-to-list.txt`).

## 6. Bad input: one error line, exit 1 (GOAL.md)

	./qwenban --level 101
	echo $?

You should see:

	qwenban: level 101 out of range 1-100
	1

(The first play's real output: `level 101 out of range 1-100`, exit 1.)

An unknown flag does the same — the game has no `--help`; the first
play's `./qwenban --help` printed `qwenban: unknown argument "--help"`
and exited 1 (NOTES.md). Any unknown argument prints one error line and
exits 1 (m1: `--nope`, `--level abc`, `--level` with no value — one
line each, exit 1, no panic).

## 7. Success 5 — solver, hints, own files, progress (0.2.0)

The 0.2.0 goal: solve, hint, play any file, keep progress.

Solve the Sokoban Wiki example — one level, one push:

	printf '#####\n#@$.#\n#####\n' > t.xsb
	./qwenban solve t.xsb
	echo $?

You should see:

	R
	0

(the push is upper case; m9 ran exactly this — `m9: ok`, NOTES.md). An
unsolvable level prints `no solution` and exits 1:

	printf '####\n#$ #\n#@.#\n####\n' > u.xsb
	./qwenban solve u.xsb
	echo $?

	no solution
	1

(m9, real output.)

The hint key: play the deadlock-designed level and press `h`:

	printf '####\n#@ #\n#$ #\n#. #\n####\n' > hint.xsb
	./qwenban play hint.xsb

press Enter, then `h`. The box shows as `B` and the status line reads:

	hint: push the box at row 3, column 2 down

Walk Right Down Down Left Up (pushing the box up into the corner) and
press `h` again:

	no solution from here: u undo, r restart

`u`, then `h`, hints again (m10 drove all of this — `play: 21 steps
passed` + `m10: ok`, NOTES.md).

Play a file of classic levels and a 20×10 eight-box level — both reach
their solved status (m11: `play: 7 steps passed` + `play: 28 steps
passed`, NOTES.md). Progress: solve level 1 of t.xsb through play,
quit, run `./qwenban play t.xsb` again — the list marks it:

	   1 ✓ best 1 moves

and the data lives in `$XDG_DATA_HOME/qwenban/progress.json` (m12,
NOTES.md).

Bad files give one error line naming file and level, exit 1, never a
panic (m13):

	./qwenban solve e1.xsb    # e1.xsb is empty
	qwenban: e1.xsb: level 1: file holds no levels    (exit 1)

And the first ten puzzles of both Boxoban sets — the committed
`levels/data/000.txt` and the hard set fetched from the REFERENCES.md
URL — each solve in seconds, every printed solution replays to
`solved` (m14: `m14: ok`, NOTES.md):

	sh checks/m14.sh

## Known deviations (recorded by the first play, NOTES.md)

The first play, blind, found three things that do not match GOAL.md;
they are recorded there for the loop, not fixed in this goal's docs:

- `--level 0` opens the level list instead of printing an error (GOAL
  says a level outside 1-100 errors); `--level 101` does error.
- Every redraw clears the whole screen first, so over SSH it flickers;
  GOAL's convention is to redraw in place.
- There is no `--help` (an unknown argument, as in step 6).

## How to quit

- In a level: press `q` — you are back at the shell, terminal exactly
  as it was (screen restored, cursor shown), exit code 0.
- `Esc` in a level goes back to the list; from the list, `q` or Esc
  quits (the list's own hint line reads `q quit`; the code exits on
  `q` or Esc).
- The first play and m2/m6 recorded the exit code 0 and the restored
  screen (`.../08-esc-back-to-list.txt`, NOTES.md).
