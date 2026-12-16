# TRY-IT — qwenban

The guide to checking qwenban yourself: build it (or take a release binary), then follow the numbered steps. Each step shows the exact command or keys to type and the real output to expect. Every output below was recorded from a real run for this goal: the command-line outputs from the headless checks (`sh checks/m3.sh`, `m5.sh`) and the play sessions in NOTES.md; the TUI screens from the 25-step arrow-key journey run 2026-12-16 (saved under `.git/openloop-evidence/devops/tryit/`, named per step) and the first-play sessions under `.git/openloop-evidence/ux/`. Milestone proofs (`sh checks/m1.sh` … `m6.sh`, one per ACCEPTANCE.md milestone) are listed in CHECKS.md.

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
0.1.0
```

2. Print the one-screen usage — keys, flags, level range — and exit 0 (evidence: `.git/openloop-evidence/help.txt`):

```
$ ./qwenban --help
qwenban — Sokoban in your terminal (100 levels)

Keys:  arrows or WASD move   u undo   r restart   Esc back   q quit
       in the level list: Up/Down or W/S select, Enter plays
Flags: --level N     start at level N (level range 1..100, 1 = first puzzle)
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

8. Press Up (back to 1), then Enter. Level 1 opens on an alternate screen: the 10×10 board, the status line and the legend (screen `t03-level1.txt`):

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
arrows/WASD move  u undo  r restart  Esc list  q quit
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
arrows/WASD move  u undo  r restart  Esc list  q quit
```

10. Press `u` — the push is undone, box and counters revert to `Level 1/100  moves 0  pushes 0` (screen `t05-undo.txt`). Press `r` — the level restarts from the start (screen `t06-restart.txt`).

11. Solve level 1 with the arrows, following the same 23-move solution as step 4: Up ×4, Down ×3, Right, Up ×4, Right, Down, Right, Up, Left, Up, Left ×3, Down, Right. With every box on a goal the status line says (screen `t07-solved.txt`):

```
Solved in 23 moves, 15 pushes. Enter: next level
```

12. Press `u` (undo still works after solving): `Level 1/100  moves 22  pushes 14` (screen `t08-undo-after-solve.txt`). Press Right again — the last box goes back onto its goal and the solved line returns (screen `t09-resolved.txt`).

13. Press Enter — level 2 starts: `Level 2/100  moves 0  pushes 0` (screen `t10-level2.txt`). Press Esc — back to the list, selection remembered on the level just played (screen `t11-list-again.txt`: `>   2`).

14. Resize the terminal window while a level is open: the board redraws to fit and the game keeps playing — no crash, no exit. Checked with tmux on 2026-12-16: window 100×40 → 60×20 mid-level-1, board and status line intact afterwards, `q` still quits (screens `.git/openloop-evidence/devops/resize/resize-before.txt` and `resize-after.txt`).

## Quit

15. Press `q` (from a level or from the list). The program ends with exit code 0 and the terminal is exactly as it was: cursor shown, screen restored, shell answering — the play runs above end on `ended` with code 0, and the first-play session's screen was the pre-launch filler again (`.git/openloop-evidence/ux/1216-2105-First-play-a-fresh-tester/`). That is how to quit; nothing to clean up.
