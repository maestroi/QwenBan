# Try it

Numbered steps a person follows, from the repo root. Each step gives
the exact command or keys, then the real output seen when running it
(Go 1.27, linux/amd64).

The commands and outputs are taken from the checks in `checks/m1.sh`
… `m11.sh` and `checks/v2-m1.sh` … `v2-m8.sh`, the first-play
evidence in
`.git/openloop-evidence/ux/1220-0102-First-play-a-fresh-tester/`
(files `01-start.txt` … `25-list-after-100.txt`) and in
`.git/openloop-evidence/ux/1220-0125-First-play-a-fresh-tester/`
(files `01-start.txt` … `17-unsolv-hint.txt`), and the `[solo]` and
`[ux]` entries in `NOTES.md`. Steps 1–9 and 12, and the `m9`/`m10`
runs in steps 9 and 14, were re-run locally on 2026-12-20 for this
guide; steps 16–18 were re-run locally again on 2026-12-20 (hard
puzzle 0, the hint after a `d` move, and progress with a fresh
`XDG_DATA_HOME`); the outputs quoted below are those runs.

## 1. Build it

```sh
go build -o qwenban .
```

No output; a `qwenban` binary appears in the current directory.
(From a release instead, see "Install" in `README.md`; the steps below
use this source build, whose version prints as `0.2.0`.)

## 2. Check the version and the help text

```sh
./qwenban --version
./qwenban --help
```

Output:

```text
qwenban 0.2.0
Usage of qwenban:
  qwenban solve <level-file>  print a solution for the first level
  qwenban play <level-file>   play a level file interactively
  -headless
    	play moves without a terminal
  -level int
    	start level N (1-100)
  -moves string
    	moves to play in headless mode (l u r d)
  -version
    	print version and exit
```

Exit code 0 for both (also `-h`).

## 3. See bad input rejected with one line and exit code 1

```sh
./qwenban --level 101; echo $?
./qwenban --level 0; echo $?
./qwenban --bogus; echo $?
```

Output:

```text
qwenban: level 101 out of range 1-100
1
qwenban: level 0 out of range 1-100
1
qwenban: flag provided but not defined: -bogus
1
```

One line each, exit code 1, no panic. (Source: `checks/m2.sh`.)

## 4. See level 1 without playing

```sh
./qwenban --headless --level 1 --moves ""
```

Output (10 rows of 10 characters, then the verdict):

```text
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
```

Exit code 0. (Source: `checks/m3.sh`; this is level 1 as drawn in
evidence `04-level1.txt`.)

## 5. Check that move case and blocked moves do nothing extra

```sh
./qwenban --headless --level 1 --moves l > /tmp/lower.txt
./qwenban --headless --level 1 --moves L > /tmp/upper.txt
diff /tmp/lower.txt /tmp/upper.txt; echo $?
./qwenban --headless --level 1 --moves "" > /tmp/empty.txt
./qwenban --headless --level 1 --moves d > /tmp/blocked.txt
diff /tmp/empty.txt /tmp/blocked.txt; echo $?
```

`diff` prints nothing and exits 0 in both comparisons: `l` and `L`
give the identical board (upper case is push notation only; the game
works out pushes itself), and `d` is blocked by the wall below the
player, so the board is unchanged. (Source: `checks/m4.sh`.)

## 6. Solve level 1 headlessly

```sh
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
```

Output:

```text
##########
###    * #
## *    *#
##   @*  #
#####    #
####   ###
#####  ###
#####  ###
##### ####
##########
solved
```

Exit code 0. Lower-case `uuuu...` gives the identical board.
(Source: `checks/m4.sh` and the `[solo]` entry in `NOTES.md`.)

## 7. See a bad move letter rejected

```sh
./qwenban --headless --level 1 --moves x; echo $?
```

Output:

```text
qwenban: invalid move 'x'
1
```

One line, exit code 1, no board printed. (Source: `checks/m4.sh`.)

## 8. Check the last level headlessly

```sh
./qwenban --headless --level 100 --moves rurrDrdLdDuuLUlDDlDldR | tail -1
```

Output:

```text
solved
```

Exit code 0. The initial board for level 100 is the one in evidence
`22-level100.txt` (10 rows, four `$`, four `.`, one `@`).

## 9. Check that every built-in level is the Boxoban level it claims to be

```sh
sh checks/m9.sh
```

Output:

```text
all 100 levels match the pinned Boxoban file
m9: OK
```

The script downloads `unfiltered/test/000.txt` at the pinned commit
in `REFERENCES.md`, splits it on its `; N` headers, and diffs
`--headless --level N --moves ""` for all N from 1 to 100 row for
row, also checking each is 10×10 with four boxes, four goals and one
player. (Source: `checks/m9.sh`; the `[solo]` entry in `NOTES.md`
recorded the same diff as `fails 0 of 100`.)

## 10. Browse the level list in a terminal

Run `./qwenban` in a terminal. The screen shows, at the top:

```text
qwenban
Select a level (1-100)
> Level 1
  Level 2
```

and at the bottom `arrows/W S move  Enter start  q/Esc quit`
(evidence `01-start.txt`).

Press `Down` once: the selection moves to `> Level 2`
(evidence `02-after-down.txt`). Press `Enter`: level 2 starts with
the status line `Level 2/100  moves 0  pushes 0` (evidence
`12-level2.txt`). Press `Esc` to return to the list, then press `q`
to quit. (Source: `checks/m8.sh`.)

## 11. Push, undo, re-push, and restart on level 1

Run `./qwenban --level 1`. The status line reads
`Level 1/100  moves 0  pushes 0`.

Press `Up` (the player pushes the box above, which moves up one
square):

```text
Level 1/100  moves 1  pushes 1
```

Press `u`: the box returns and the status reads
`Level 1/100  moves 0  pushes 0`. Press `Up` again and the push
happens again. Press `r` and the level restarts at `moves 0  pushes 0`.
Then press `q` to quit. (Source: `checks/m5.sh` and `checks/m6.sh`;
the same push status is in evidence `19-after-lower-w-in-level.txt`
after `w`.)

## 12. Solve level 1 from the list, undo the last push, push again, and move on

Run `./qwenban` (the level list) and press `Enter` to start Level 1.
Then press, in order:

```text
Up Up Up Up  Down Down Down  Right  Up Up Up Up  Right  Down Right
Up Left Up Left Left Left  Down Right
```

The status line reads:

```text
Solved in 23 moves, 15 pushes. Enter: next level
```

Press `u`: the status reads `Level 1/100  moves 22  pushes 14` and
the last-pushed box is back off its goal. Press `Right` again: the
status reads `Solved in 23 moves, 15 pushes. Enter: next level`
again. Press `Enter`: level 2 starts at
`Level 2/100  moves 0  pushes 0`. Press `q` to quit.
(Source: re-run with `openloop play` for this guide — 36 steps
passed; the same screens are evidence `09-solved.txt`,
`10-after-undo.txt`, `11-after-redo.txt` and `12-level2.txt`, and
`checks/m6.sh` / `checks/m7.sh`.)

## 13. Solve level 100 and return to the list

Run `./qwenban --level 100`. Press, in order:

```text
Right Up Right Right Down Right Down Left Down Down Up Up Left Up
Left Down Down Left Down Left Down Right
```

The status line reads:

```text
Solved in 22 moves, 9 pushes. Enter: next level
```

Press `Enter`: the level list returns, with the selection back at
`> Level 1` (evidence `25-list-after-100.txt`). Press `q` to quit.
(Source: `checks/m7.sh`; evidence `22-level100.txt` and
`24-level100-solved.txt`.)

## 14. Check quitting restores the terminal and resizing redraws

```sh
sh checks/m10.sh
```

Output:

```text
play: 4 steps passed
resize redraw and terminal restore OK
m10: OK
```

The script quits from a level and checks the pre-launch screen is
back with the shell usable, then drives the binary over a pty,
resizes it from 80×24 to 60×16, and checks the board and status are
redrawn in place and that quitting exits the alternate screen and
shows the cursor. (Source: `checks/m10.sh` and the `[solo]` entry
in `NOTES.md`; `openloop play` has no resize step, so the resize
half uses that pty harness.)

To see the same thing by hand: run `./qwenban --level 1`, resize
the terminal window, and watch the board and status redraw in
place. Then press `q` — the terminal is exactly as it was before
the launch, cursor shown, and the shell prompt is back. That is
how you quit from a level; from the level list, `q` or `Esc` quits
the same way.

## 15. Solve a level file

```sh
printf '#####\n#@$.#\n#####\n' > trivial.xsb
./qwenban solve trivial.xsb; echo $?
printf '#####\n#@# #\n#$ .#\n#####\n' > unsolvable.xsb
./qwenban solve unsolvable.xsb; echo $?
```

Output:

```text
R
0
no solution
1
```

The trivial level is solved with one push to the right (`R`).
The second level cannot be solved, so `solve` prints exactly
`no solution` and exits 1. (Source: `checks/v2-m2.sh`.)

## 16. Solve a hard Boxoban puzzle

Download `hard/000.txt` at the pinned commit in `REFERENCES.md`
and split out puzzle 0 (the first `; 0` section) into its own
file, exactly as `checks/v2-m3.sh` and the CI solver smoke do:

```sh
curl -fsSL -o /tmp/hard.txt https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/hard/000.txt
python3 - <<'PY'
import re
sections = re.split(r'^; (\d+)\s*$', open('/tmp/hard.txt').read(), flags=re.M)
rows = [l for l in sections[2].strip("\n").splitlines() if l]
open('hard-0.xsb', 'w').write("\n".join(rows) + "\n")
PY
cat hard-0.xsb
```

The board is:

```text
##########
######## #
#######  #
#######$ #
#######  #
######. .#
###### $.#
#####  #$#
#####. $@#
##########
```

Then:

```sh
./qwenban solve hard-0.xsb
```

Output (a few milliseconds on this machine):

```text
UUddLLrruuLrddlluUruuruulDDrDDllddrrUUUUluurDldDrdddlluuRuuurD
```

Exit code 0, one line of `l u r d` letters with upper case for
pushes. (Source: `checks/v2-m3.sh` and the CI solver smoke; the
`[ux]` entry in `NOTES.md` recorded the same puzzle solved in
0.005s.) `sh checks/v2-m3.sh` does this for the first ten
puzzles of both the `unfiltered` and `hard` sets, replays each
solution, and replays the `unfiltered` ones with
`--headless --level N --moves <solution>` (also lower-cased),
which ends `solved`.

## 17. Ask for a hint while playing

Run `./qwenban --level 1` in a terminal and press `h`. The
screen shows:

```text
##########
###    . #
## .   $.#
##    .$ #
#####    #
####   ###
##### $###
#####H ###
#####@####
##########
hint: push the box at row 8, column 6 up
arrows/WASD move  u undo  r restart  Esc list  q quit  h hint
```

The `H` marks the box to push next. Press `Up` to push it, then
`h` again for the next hint — hints also work after your own
moves. (Source: `checks/v2-m4.sh`; evidence `03-after-hint.txt`.)

To see a hint after your own move in a custom file, write this
`two.xsb` and play it:

```sh
printf '%s\n' '#####' '#@  #' '# $ #' '#  .#' '#####' > two.xsb
./qwenban play two.xsb
```

Press `Enter` to start level 1, then press `d` (the WASD key
for right, not the `Down` arrow). The status reads
`Level 1/1  moves 1  pushes 0`. Press `h`: the screen shows

```text
#####
# @ #
# H #
#  .#
#####
hint: push the box at row 3, column 3 down
arrows/WASD move  u undo  r restart  Esc list  q quit  h hint
```

That screen matches evidence `15-after-hint-after-move.txt`
(after `type "d"` in the `[ux]` first play), re-run locally for
this guide. If you push a box into a corner (for example
`Up Up Up Right Down` on level 1), `h` reports:

```text
no solution from here: u undo, r restart
```

Press `u` twice and `h` again and a hint returns.
(Source: `checks/v2-m4.sh`; evidence `17-unsolv-hint.txt` shows
the same status on the unsolvable level from step 15.)

## 18. Play your own level file, and keep progress

Start with a fresh progress directory so the first list has no
marks yet:

```sh
export XDG_DATA_HOME=$(mktemp -d)
printf '%s\n' '; 0' '#####' '#@$.#' '#####' '' '; 1' '######' '#@.$#' '######' > levels.xsb
./qwenban play levels.xsb
```

The list is titled `levels.xsb` and shows `Select a level (1-2)`.
Press `Enter` and play level 1: `Right` solves it
(`Solved in 1 moves, 1 pushes. Enter: next level`). Press `q`
to quit, then run `./qwenban play levels.xsb` again — the list
now shows:

```text
> Level 1 ✓ best 1 moves
  Level 2
```

Progress is stored under `$XDG_DATA_HOME/qwenban/` (default
`~/.local/share/qwenban/`), separately for each file.
(Source: `checks/v2-m5.sh` and `checks/v2-m6.sh`, evidence
`05-custom-list.txt`, `06-custom-level.txt`,
`09-custom-list-after-solve.txt` and `11-two-list.txt`; the
fresh-`XDG_DATA_HOME` run above was re-run locally for this
guide.)

The same works for a 20×10 level with eight boxes. Create
`big.sok` exactly as `checks/v2-m5.sh` does, then play it:

```sh
python3 - <<'PY'
w, h = 20, 10
grid = [[' '] * w for _ in range(h)]
for x in range(w):
    grid[0][x] = '#'; grid[h-1][x] = '#'
for y in range(h):
    grid[y][0] = '#'; grid[y][w-1] = '#'
grid[1][1] = '@'
for x, y in [(3, 2), (6, 2), (9, 2), (12, 2), (15, 2), (4, 6), (9, 6), (14, 6)]:
    grid[y][x] = '$'
for x, y in [(17, 2), (3, 4), (8, 4), (13, 4), (18, 4), (5, 8), (10, 8), (16, 8)]:
    grid[y][x] = '.'
open('big.sok', 'w').write('\n'.join(''.join(r) for r in grid) + '\n')
PY
./qwenban play big.sok
```

The list shows `Select a level (1-1)`; press `Enter` and the
board is 20 wide and 10 high, with eight `$` and eight `.`,
at `moves 0`.

## 19. See bad level files rejected

```sh
printf '' > empty.xsb
./qwenban play empty.xsb; echo $?
./qwenban solve empty.xsb; echo $?
```

Output:

```text
qwenban: empty.xsb: level 1: no levels in file
1
qwenban: empty.xsb: level 1: no levels in file
1
```

A level not closed by walls or with different numbers of
boxes and goals gives the same kind of one-line error naming
the file and level, exit code 1, no panic.
(Source: `checks/v2-m7.sh`.)

## 20. Quit

If you are still in the level list, press `q` or `Esc`. If you
are in a level, press `Esc` to go back to the list and then
`q` (or `Esc`) to quit, or press `q` in the level to quit
directly. Either way the terminal is left exactly as it was:
the alternate screen is left, the cursor is shown, and the
shell prompt is back. (Source: `checks/m8.sh` and
`checks/m10.sh`; evidence `01-start.txt` is the list before
any key is pressed.)
