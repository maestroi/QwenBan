# TRY-IT — qwenban

The guide to checking qwenban yourself: build it (or take a release binary), then follow the numbered steps. Each step shows the exact command or keys to type and the real output to expect. The outputs below were recorded from real runs: the 0.1.0 sessions (headless checks `sh checks/m3.sh`, `m5.sh`; the 25-step arrow-key journey under `.git/openloop-evidence/devops/tryit/`; first-play sessions under `.git/openloop-evidence/ux/`) and the 0.2.0 runs of steps 1, 2, 15–20 below. The CLI and level-file examples, `./verify.sh` and `sh checks/s-m6.sh` (step 21), and the checks `s-m2`, `s-m3`, `s-m4`, `s-m5` were re-run on the current tree on 2026-12-16 (after the level-validation fixes): every check prints OK and every quoted output is unchanged. Milestone proofs (`sh checks/m1.sh` … `m6.sh` and `sh checks/s-m1.sh` … `s-m6.sh`, one per ACCEPTANCE.md milestone) are listed in CHECKS.md.

## Build

Go 1.27, from the repository root:

```
$ go build -o qwenban .
$ ls qwenban
qwenban
```

(Or download `qwenban-linux-amd64` from the Releases page, `chmod +x` it, and use that instead of `./qwenban` throughout.)

## Command line

1. Print the version:

```
$ ./qwenban --version
0.2.0
```

2. Print the one-screen usage — subcommands, keys, flags, level range — and exit 0 (evidence: `.git/openloop-evidence/help.txt` for 0.1.0; the 0.2.0 run below):

```
$ ./qwenban --help
qwenban — Sokoban in your terminal (100 built-in levels)

Usage: qwenban [flags]     play the 100 built-in levels
       qwenban play FILE   play the levels of a standard Sokoban file
       qwenban solve FILE  print a solution for the file's first level

Keys:  arrows or WASD move   h hint   u undo   r restart   Esc back   q quit
       in the level list: Up/Down or W/S select, Enter plays
Flags: --level N     start at level N (built-in range 1..100, 1 = first puzzle)
       --file F      level file for --headless (play level N of F)
       --headless    print the final board and "solved", no terminal
       --moves STR   apply moves (letters l u r d, either case)
       --version     print the version
$ echo $?
0
```

3. Look at level 1 without a terminal — headless mode prints the level's rows in the standard Sokoban characters (`#` wall, `@` player, `$` box, `.` goal, space floor) and ends on `solved`/`not solved` (proof: `sh checks/m3.sh` diffs the rows against the pinned Boxoban file):

```
$ ./qwenban --headless --level 1 --moves ''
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

4. Play level 1 headless with a known 23-move solution. Moves are the Sokoban letters `l u r d`, either case (upper case = a push); a blocked move does nothing, as in the game:

```
$ ./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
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

5. A letter that is no move, or a level outside 1–100, is a one-line error and exit code 1, never a panic (proof: `sh checks/m5.sh`):

```
$ ./qwenban --headless --level 1 --moves x; echo $?
qwenban: 'x' is not a move letter (use l u r d, either case)
1
$ ./qwenban --level 0; echo $?
qwenban: level 0 out of range 1..100
1
```

6. Every built-in level is the Boxoban level it claims to be — level N is puzzle N-1 of the pinned `unfiltered/test/000.txt`, drawn row for row (needs network; the check diffs all 100 levels against the fetched file):

```
$ sh checks/m4.sh
m4: OK (100 levels match the pinned Boxoban file row for row)
```

(Re-run 2026-12-16 inside `sh checks/s-m6.sh`: `s-m6: OK`, so m4 passed there too.)

## Play

7. Run the game: `./qwenban`. The level list opens — 15 of the 100 levels on screen, a `Levels lo–hi of 100` header showing your position, the `>` marker on the selection. Press Down once; the marker moves from 1 to 2 (screen `t02-list-down.txt`):

```
qwenban - Sokoban, 100 Boxoban levels
Levels 1–15 of 100

    1
>   2
    3
...
   15

Up/Down or W/S select  Enter play  q quit
```

8. Press Up (back to 1), then Enter. Level 1 opens on an alternate screen: the 10×10 board, the status line and the legend (0.1.0 screen `t03-level1.txt`; the 0.2.0 capture `.git/openloop-evidence/devops/tryit-020/level1.txt` looks the same but with `h hint` in the legend):

```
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
arrows/WASD move  h hint  u undo  r restart  Esc list  q quit
```

9. Press Up once. The player walks into the box above him and pushes it up one square (the box on row 8 of the board moves up); the counters count the move and the push (screen `t04-push.txt`):

```
##########
###    . #
## .   $.#
##    .$ #
#####    #
####   ###
#####$$###
#####@ ###
##### ####
##########

Level 1/100  moves 1  pushes 1
arrows/WASD move  h hint  u undo  r restart  Esc list  q quit
```

10. Press `u` — the push is undone, box and counters revert to `Level 1/100  moves 0  pushes 0` (screen `t05-undo.txt`). Press `r` — the level restarts from the start (screen `t06-restart.txt`).

11. Solve level 1 with the arrows, following the same 23-move solution as step 4: Up ×4, Down ×3, Right, Up ×4, Right, Down, Right, Up, Left, Up, Left ×3, Down, Right. With every box on a goal the status line says (screen `t07-solved.txt`):

```
Solved in 23 moves, 15 pushes. Enter: next level
```

12. Press `u` (undo still works after solving): `Level 1/100  moves 22  pushes 14` (screen `t08-undo-after-solve.txt`). Press Right again — the last box goes back onto its goal and the solved line returns (screen `t09-resolved.txt`).

13. Press Enter — level 2 starts: `Level 2/100  moves 0  pushes 0` (screen `t10-level2.txt`). Press Esc — back to the list, selection remembered on the level just played (screen `t11-list-again.txt`: `>   2`).

14. Resize the terminal window while a level is open: the board redraws to fit and the game keeps playing — no crash, no exit. Checked with tmux on 2026-12-16: window 100×40 → 60×20 mid-level-1, board and status line intact afterwards, `q` still quits (screens `.git/openloop-evidence/devops/resize/resize-before.txt` and `resize-after.txt`).

## Solver, hints, your own files, progress (0.2.0)

15. Solve a level file. The Sokoban Wiki's example — one box, one goal — is solved with one right push; the solution replays through the game's own rules to `solved`:

```
$ printf '#####\n#@$.#\n#####\n' > t.xsb
$ ./qwenban solve t.xsb
R
$ ./qwenban --headless --file t.xsb --level 1 --moves R
#####
# @*#
#####
solved
```

16. A position with no solution says so and exits 1:

```
$ printf '#####\n#$@.#\n#####\n' > dead.xsb
$ ./qwenban solve dead.xsb; echo $?
no solution
1
```

17. Hard Boxoban puzzles (the `hard` set, pinned URL in REFERENCES.md) are solved in seconds, not minutes — the first ten of each set all solve and replay to `solved` (`sh checks/s-m2.sh`; every puzzle took under a second on this box). One real run, puzzle `hard/000.txt`:

```
$ ./qwenban solve h00.xsb
UUddLLrruuLrddlluUruuruulDDrDDllddrrUUUUluurDldDrdddlluuRuuurD
$ ./qwenban --headless --file h00.xsb --level 1 --moves "$(./qwenban solve h00.xsb)" | tail -1
solved
```

18. Press `h` while playing: the box to push next is marked on the board (reverse video) and the status line names the push (screen `.git/openloop-evidence/devops/tryit-020/hint.txt`):

```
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

hint: push the box at row 8, column 6 up
arrows/WASD move  h hint  u undo  r restart  Esc list  q quit
```

Make a wrong push (Up, Right, Up on level 1) and press `h` again — the position is still solvable, so the next push is named. Push a box into a dead corner (Up ×3, Right, Down) and press `h`:

```
no solution from here: u undo, r restart
```

Undo brings the hint back. Any move, undo, restart or level change clears the hint.

19. Play your own level file: `./qwenban play t.xsb` opens the level list for the file's levels, titled by the file name and numbered from 1; Enter plays them like the built-ins. Boxoban files (`; N` headers) work the same. A file with no level, a level not closed by walls, or differing box/goal counts gives a one-line error naming the file and level, exit 1, never a panic:

```
$ ./qwenban play levels.xsb; echo $?
qwenban: levels.xsb: level 1 is not closed by walls
1
$ ./qwenban play other.xsb; echo $?
qwenban: other.xsb: level 1 has 1 boxes and 2 goals
1
```

(These exact lines print on the current tree, re-run 2026-12-16.) The classic files play end to end in `sh checks/s-m4.sh`: the Wiki example — list `1 level from wiki.xsb`, Enter, one Right → `Solved in 1 moves` — and a 20×10 level with eight boxes, whose 20-wide board appears on screen in the standard characters; a Boxoban-style `; N` file plays the same way. Re-run 2026-12-16: `s-m4: OK`.

20. Progress is kept between sessions. Solve the level of `t.xsb` (Right), quit, and start `./qwenban play t.xsb` again: the list marks the solved level with `✓` and the best result, and the data file lives under `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`), one per level source:

```
qwenban - Sokoban, 1 level from t.xsb
Levels 1–1 of 1

>   1 ✓ best 1 moves
```

(Re-run 2026-12-16: `sh checks/s-m5.sh` → `s-m5: OK` — the mark appears after the restart and a re-solve does not lower the best.)

21. Nothing else broke: the repo gate and every earlier check still pass on this tree:

```
$ ./verify.sh
==> gofmt -l .
==> go vet ./...
==> go build -o <tmp>/qwenban .
==> go test ./...
ok  	qwenban	(cached)
ok  	qwenban/internal/game	(cached)
ok  	qwenban/internal/levels	(cached)
ok  	qwenban/internal/progress	(cached)
ok  	qwenban/internal/solve	(cached)
ok  	qwenban/internal/xsb	(cached)
verify.sh: OK
$ sh checks/s-m6.sh
s-m6: OK
```

(`./verify.sh` is gofmt, vet, build and test; `sh checks/s-m6.sh` additionally re-runs the earlier milestone checks m1–m6 — level source, headless rows, bad-input errors, version 0.2.0, CI and release workflows, README coverage. Both run on 2026-12-16, after the fixes.)

## Quit

22. Press `q` (from a level or from the list). The program ends with exit code 0 and the terminal is exactly as it was: cursor shown, screen restored, shell answering — the play runs above end on `ended` with code 0, and the first-play session's screen was the pre-launch filler again (`.git/openloop-evidence/ux/1216-2105-First-play-a-fresh-tester/`). That is how to quit; nothing to clean up.
