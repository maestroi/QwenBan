# TRY-IT.md — check qwenban 0.2.0 yourself

This is the guide a person follows to check this goal (GOAL.md — the
solver, the hint key, your own level files, and kept progress)
themselves. Every step below is something the play tests and checks
actually ran: the real output is quoted from NOTES.md, and the screens
it should match are named from
`.git/openloop-evidence/ux/1216-1618-First-play-a-fresh-tester/` (the
first play of this goal, recorded as 01–20). Sections 1–4 walk GOAL.md's
four "Success looks like" outcomes in order, section 5 covers the
one-line errors, and the guide ends with how to quit.

## What to install or build

- Go 1.27 to build from source — or the linux/amd64 v0.2.0 binary from
  the GitHub Releases, once the release is out (README.md, Install).
- Build from a clone of this repo and check it:

	git clone <this repo> && cd qwenban
	go build -o qwenban .
	./qwenban --version

You should see, on one line:

	0.2.0

(Real output: a fresh clone of this repo in a temp dir, built with the
commands above — NOTES.md, 2026-12-16.)

## 1. Nothing breaks (Success 1)

The repo's own gate, then the loop of every old check:

	./verify.sh

You should see, ending:

	verify: ok

(Real output: NOTES.md.)

	sh checks/m8.sh

You should see:

	m8: ok

(m8 loops m1–m7 with no FAIL, plus the headless oracle on level 1 —
real output, NOTES.md.)

A quick TUI sanity walk — the first play drove exactly this and every
step passed (23 steps passed, NOTES.md):

	Type:

	./qwenban

You should see the level list, levels 1 to 100, level 1 selected (the
selection shows in reverse video in a real terminal):

	qwenban - level list
	arrows/WASD move  Enter play  q quit
	   1  ✓ best 42 moves
	   2
	   ...

(`.../01-start.txt` — the `✓ best 42 moves` is the tester's own progress
from an earlier session; a clean store starts unmarked.)

Press Down, then Enter. You should see the level 2 board and:

	Level 2/100  moves 0  pushes 0

(`.../03-level2-start.txt`.) Then:

1. Press `d`: the box in front is pushed — `moves 1  pushes 1`
   (`.../04-after-d.txt`).
2. Press `w`: a wall — nothing changes, the counters stay
   (`.../05-after-w.txt` still `moves 1  pushes 1`).
3. Press `h`: the box to push shows as `B` and the status line reads
   `hint: push the box at row 3, column 3 right`
   (`.../06-after-h.txt`).
4. Press `u`: back to `moves 0  pushes 0` (`.../07-after-u.txt`);
   press `r`: the level restarts (`.../08-after-r.txt`).
5. Press Esc: back to the list (`.../09-back-to-list.txt`).
6. Press `q`: quit — see "How to quit" at the end.

## 2. The solver solves both Boxoban sets (Success 2)

The first ten of `unfiltered/test/000.txt` and the first ten of
`hard/000.txt` (the hard file fetched from the pinned REFERENCES.md
URL), each written to its own `.xsb`, each solved in seconds, every
printed solution replayed to `solved` — this is what checks/m14.sh ran:

	sh checks/m14.sh

You should see:

	m14: ok

(Real output: NOTES.md — every solve under 5 s, every replay ending
`solved`.)

A quick pair by hand (m9 ran exactly this — real output, NOTES.md):

	printf '#####\n#@$.#\n#####\n' > t.xsb
	./qwenban solve t.xsb
	echo $?

You should see:

	R
	0

(The Wiki example solves with one push, upper case; m9: ok.)

	printf '####\n#$ #\n#@.#\n####\n' > u.xsb
	./qwenban solve u.xsb
	echo $?

You should see:

	no solution
	1

(A cornered box has no solution, exit 1; m9, real output.)

And one replay by hand (0.2.0 session, NOTES.md):

	./qwenban --headless --file t.xsb --level 1 --moves rr

You should see the board rows and then `solved`, exit 0 — headless
replay takes the same `l u r d` letters the solver prints (either
case; the game works the pushes out itself).

## 3. The hint key leads you in (Success 3)

The exact sequence checks/m10.sh drove on the deadlock-designed level
(`play: 21 steps passed` + `m10: ok`, NOTES.md):

	printf '####\n#@ #\n#$ #\n#. #\n####\n' > hint.xsb
	./qwenban play hint.xsb

Press Enter. You should see:

	Level 1/1  moves 0  pushes 0

Press `h`. The box shows as `B` and the status line reads:

	hint: push the box at row 3, column 2 down

Walk Right, Down, Down, Left, Up — the last push puts the box in the
corner and the position cannot be solved any more. The status reads
`moves 5  pushes 1`. Press `h` again:

	no solution from here: u undo, r restart

Press `u` (the status goes back to `moves 4  pushes 0`), then `h`
again — the hint returns. Press `q` to quit. (The first play saw the
same hint shape on built-in level 2: `.../06-after-h.txt`.)

## 4. Your own level files, and progress that survives (Success 4)

checks/m11.sh played the Wiki example and a 20×10 eight-box level
through `play` to their solved status (`play: 7 steps passed` +
`play: 28 steps passed` + `m11: ok`, NOTES.md — the eight-box level
ending `Solved in 22 moves, 8 pushes.`). Do the Wiki example by hand:

	printf '#####\n#@$.#\n#####\n' > wiki.xsb
	./qwenban play wiki.xsb

The list opens titled by the file name, with one level:

	wiki.xsb - level list
	arrows/WASD move  Enter play  q quit
	   1

(`.../10-play-wiki-list.txt`.) Press Enter: `Level 1/1  moves 0
pushes 0` (`.../11-wiki-level.txt`). Press Right (or `d`):

	Solved in 1 moves, 1 pushes. Enter: next level

(`.../12-wiki-solved.txt` — the first play's real screen.)

Now the progress, in an isolated data dir so your real one stays clean
(this is what checks/m12.sh did — `m12: ok`, NOTES.md):

	mkdir -p /tmp/qb-try
	XDG_DATA_HOME=/tmp/qb-try ./qwenban play wiki.xsb

Solve it again (Enter, Right), press `q`, and run the same command
again. The list now marks the level:

	   1 ✓ best 1 moves

and the data lives in `/tmp/qb-try/qwenban/progress.json` (m12: the
mark survives the restart; the first play saw the same with the real
store, 2/2 runs — `.../13-wiki-solved-again.txt`, NOTES.md).

The first play also made a scattered 20×10 eight-box `big.xsb`:
`solve` → 66 moves in 0.16 s, the solution replayed headless to
`solved`, and TUI play works on it (`.../14-big-list.txt`,
`.../15-big-start.txt`, NOTES.md).

## 5. Bad input: one line, exit 1

	./qwenban --level 0
	echo $?

You should see:

	qwenban: level 0 out of range 1-100
	1

(Real output: the M1 boundary fix — NOTES.md.) An unknown argument
does the same — `./qwenban --nope` prints
`qwenban: unknown argument "--nope"` and exits 1 (m1).

A bad level file gives one line naming the file and the level, exit 1,
never a panic (m13: ok, NOTES.md; the three lines re-run for this
guide):

	printf '' > e1.xsb
	./qwenban solve e1.xsb
	qwenban: e1.xsb: level 1: file holds no levels    (exit 1)

	printf '#####\n#@$.#\n' > e2.xsb
	./qwenban solve e2.xsb
	qwenban: e2.xsb: level 1: not closed by walls    (exit 1)

	printf '#######\n#@$$.#\n#######\n' > e3.xsb
	./qwenban solve e3.xsb
	qwenban: e3.xsb: level 1: 2 boxes, 1 goals    (exit 1)

## Known quirks (recorded by the first play, NOTES.md)

What the first play found that a player might not expect — recorded
here so you know what you will see; this goal does not fix them:

- Every key press clears the whole screen and redraws it: over a slow
  link the list flickers (raw capture of `ddq`: one `\e[2J` per key,
  three in all).
- There is no `--help`: it prints `qwenban: unknown argument
  "--help"` and exits 1 (the first play's real output).
- Uppercase `W A S D` does nothing — only the arrow keys and lowercase
  `w a s d` move (`.../20-after-D.txt` stays `moves 0  pushes 0`).
- The solver's letters are not keys in the play screen: typing
  `l u r d` moves (`d`), restarts (`r`) and undoes (`u`). To replay a
  solution, use `--headless --moves`, or press the arrow keys.

## How to quit

- In a level: press `q` — you are back at the shell, terminal exactly
  as it was (alternate screen left, cursor shown), exit code 0.
- In the list: `q` or Esc quits.
- `Esc` in a level returns to the list (`.../09-back-to-list.txt`).
- The first play and m2/m6 recorded the exit code 0 and the restored
  screen (NOTES.md).