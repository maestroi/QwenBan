# Try it

What to install or build: Go 1.27 or newer, then build from the repo root
(`go build -o qwenban .`), or — once the `v0.2.0` tag is pushed — download
the linux amd64 `qwenban` binary from the GitHub Release (suggested tag:
NOTES.md, last entry). You need a terminal 80x24 or larger; the network is
only needed for step 8 (it fetches the pinned Boxoban file to compare
against).

Every output below is quoted from what actually ran on go1.27.0
linux/amd64: the solo verification (NOTES.md, milestones M1-M7 for 0.2.0)
and two fresh blind play tests through `openloop play` (NOTES.md,
`[ux] First play`) — on the 0.1.0 build (screens under
`.git/openloop-evidence/ux/1216-1802-First-play-a-fresh-tester/`,
abbreviated `evidence/1802/`) and on 0.2.0 (screens under
`.git/openloop-evidence/ux/1216-1903-First-play-a-fresh-tester/`,
abbreviated `evidence/1903/`). The board, status and hint lines are the
same in both; the list screen gained the progress marks in 0.2.0, so
step 3's fresh list is re-recorded at release prep
(`.git/openloop-evidence/devops/release-prep-fresh-list.txt`, empty
progress store). Headless outputs in step 10 and the errors in steps 9
and 13 were re-run at release prep (NOTES.md, [devops] 2026-12-16) and
match.

1. Build the game:

       go build -o qwenban .

   No output on success (the binary is never committed; README, Install).

2. Check the version:

       ./qwenban --version
       qwenban 0.2.0

   (NOTES.md M1; the version is the manifest value in `main.go`, and the
   release workflow requires a `v0.2.0` tag's `--version` to print it.)

3. Play level 1 from the list. Run `./qwenban`. The level list appears:
   levels 1-100 on a 10x10 grid, level 1 selected (reverse video), with
   the hint line `arrows/WASD move  Enter start  q quit`:

       qwenban - Sokoban: levels 1-100

         1   2   3   4   5   6   7   8   9  10
        11  12  13  14  15  16  17  18  19  20
        ...
        91  92  93  94  95  96  97  98  99 100

       arrows/WASD move  Enter start  q quit

   That screen should match `evidence/devops/release-prep-fresh-list.txt`
   (re-recorded with an empty progress store; with solved levels the grid
   gains `✓` marks and a best line — step 13). Keys here:
   arrows or W A S D move the selection, Enter starts the selected level,
   `q` or Esc quits. (NOTES.md M4; play test `evidence/1802/11-list-s.txt`,
   `evidence/1802/17-s-enters-11.txt`: `s`+Enter also reaches level 11.)

4. Press Enter. Level 1's board appears — standard Sokoban characters
   (`#` wall, `@` player, `$` box, `.` goal), the status line
   `Level 1/100  moves 0  pushes 0` and the hint line
   `arrows/WASD move  u undo  r restart  Esc list  q quit`:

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

   That screen should match `evidence/1802/02-level1.txt` (the board rows
   are unchanged in 0.2.0 — the same rows reappear in
   `evidence/1903/08-restart.txt`); the same board is
   printed by `./qwenban --headless --level 1 --moves ""` (step 10).

5. Solve it (GOAL.md "Success looks like" 1). Press the arrow keys for
   puzzle 0's solution — Up x4, Down x3, Right, Up x4, Right, Down,
   Right, Up, Left, Up, Left x3, Down, Right (23 moves, 15 pushes;
   NOTES.md M3/M5, headless sequence in step 10). The counters match the
   moves made on every screen — after the first four pushes the status
   line reads `Level 1/100  moves 4  pushes 4` (play test,
   `evidence/1802/03-4pushes.txt`). A move into a wall counts nothing (M4).
   The last push lands the fourth box on a goal and the status line
   reads:

       Solved in 23 moves, 15 pushes. Enter: next level

   That screen should match `evidence/1802/06-solved.txt`. The sequence
   still solves on 0.2.0 — CI runs it headless today — and the solved
   line's format is re-recorded on 0.2.0 in `evidence/1903/12-solved.txt`.
   The play test solved the same level a different way with 52 moves and
   its counters read `Solved in 52 moves, 17 pushes. Enter: next level`
   (`evidence/1802/09-solved.txt`) — the counters always follow the moves
   you made.

6. Undo and redo (still "Success looks like" 1). Press `u`: the last push
   is undone with its box and the counters go back (NOTES.md M5):

       Level 1/100  moves 22  pushes 14

   Press Right (the last move's direction): the box goes back on the goal
   and the solved line returns (M5). `u` and `r` keep working after the
   level is solved: on the play test's 52-move run, `u` after solving
   gave `moves 51  pushes 16` (`evidence/1802/19-solved-undo.txt`) and
   `r` gave `moves 0  pushes 0` (`evidence/1802/20-solved-restart.txt`,
   same as M5 here; on 0.2.0 the counters after undo and restart are
   re-recorded in `evidence/1903/07-undo2.txt` and `08-restart.txt`).

7. Go on. Press Enter: level 2 starts fresh (NOTES.md M5):

       Level 2/100  moves 0  pushes 0

   with level 2's board (`evidence/1802/10-level2.txt`). Press Esc: back
   to the level list (`evidence/devops/release-prep-fresh-list.txt`).

8. Every level is the Boxoban level it claims to be (GOAL.md "Success
   looks like" 2): level N is puzzle N-1 of the pinned
   `unfiltered/test/000.txt`, drawn row for row. The check that ran is
   the repository's own test against the upstream file (needs network):

       go test ./... -run TestLevelsMatchUpstream -v

   It fetches the pinned file and diffs all 100 embedded levels row for
   row; you should see `PASS` (NOTES.md M2; `sh checks/m2.sh` →
   `m2: OK`).

9. Start a level directly and feed it bad input:

       ./qwenban --level 5

   opens level 5 (`Level 5/100  moves 0  pushes 0`; NOTES.md M4 — `w`
   then reads `moves 1  pushes 0`). `--level 100` renders level 100
   directly (`evidence/1802/16-level100.txt`). Outside 1-100 or an unknown
   flag is a one-line error and exit code 1, never a panic (NOTES.md M1,
   re-run at release prep — `echo $?` prints 1):

       ./qwenban --level 0
       qwenban: level 0 out of range (want 1-100)

       ./qwenban --level 101
       qwenban: level 101 out of range (want 1-100)

       ./qwenban --bogus
       qwenban: unknown flag "--bogus"

10. Headless mode, no terminal needed (GOAL.md "Success looks like" 3):

        ./qwenban --headless --level 1 --moves u

    prints the final board (the level's rows, standard characters) and
    `not solved` as the last line, exit code 0 (NOTES.md M3, re-run
    at release prep):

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
        not solved

    `U` gives the same board (upper case marks a push; the game works
    out pushes itself), and `d` — into the wall below the player — is
    blocked and leaves the board unchanged (M3). A letter that is no
    move is a one-line error and exit 1 (re-run at release prep):

        ./qwenban --headless --level 1 --moves lxl
        qwenban: bad move "x": want l u r d (any case)

    Puzzle 0's winning sequence (from the BFS solver, NOTES.md M3) prints
    the solved board and ends (re-run at release prep):

        ./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr | tail -1
        solved

11. Solve a level file (GOAL.md "Success looks like" 2). The Sokoban Wiki
    example in `testdata/wiki.xsb` needs one push:

        ./qwenban solve testdata/wiki.xsb
        R

    Exit code 0; the letters are the standard solution letters, upper
    case where a box is pushed. A stuck position prints `no solution`
    and exits 1 (`testdata/unsolvable.xsb` has a box in a dead corner;
    `sh checks/g2-m2.sh` solves the first ten Boxoban `unfiltered` and
    `hard` puzzles in testdata and replays them, all in seconds). The
    0.2.0 play test re-ran the CLI the same day: `solve wiki.xsb` → `R`
    exit 0, unsolvable → `no solution` exit 1, hard-01/05/09/10 solved in
    ≤0.01s (NOTES.md, `[ux] 1216-1903`).

12. Take a hint while playing. Run `./qwenban --level 1` and press `h`:
    the board marks the box to push next in reverse video and the status
    line names the push (rows/columns from 1, top left):

        hint: push the box at row 8, column 6 up

    That exact line is recorded on 0.2.0 in `evidence/1903/09-hint.txt`
    (NOTES.md M3; `sh checks/g2-m3.sh` follows the hint's solution push
    by push to `solved`). The hint follows the position after a push of
    your own (`evidence/1903/16-wasd-hint-after-move.txt`:
    `hint: push the box at row 7, column 6 up`); after a wrong push it
    still leads while a solution exists (`evidence/1903/18-deadlock-hint.txt`:
    `hint: push the box at row 3, column 4 right`, on
    `testdata/deadlock.xsb`), and a position that can no longer be
    solved says `no solution from here: u undo, r restart`
    (`evidence/1903/19-unsolvable-hint.txt`).

13. Play your own level file, and keep the progress. `testdata/classic.xsb`
    holds the Wiki example and a 20x10 eight-box level:

        ./qwenban play testdata/classic.xsb

    opens a list titled by the file name, numbered from 1:

        qwenban - Sokoban: classic.xsb levels 1-2

          1   2

        arrows/WASD move  Enter start  q quit

    Solve level 1 (one Right push), quit with `q`, start again: level 1
    is marked `✓ 1` and selecting it reads `✓ 1: best 1 moves`. Progress
    lives in `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`),
    one JSON file per level file (NOTES.md M4-M5;
    `sh checks/g2-m4.sh`, `sh checks/g2-m5.sh`). The 0.2.0 play test did
    the same on a one-level file: titled list
    `qwenban - Sokoban: my.xsb levels 1-1`
    (`evidence/1903/11-file-list.txt`), solve
    `Solved in 1 moves, 1 pushes. Enter: next level`
    (`evidence/1903/12-solved.txt`), and after quitting and relaunching
    the mark and best survive: `✓ 1` with `✓ 1: best 1 moves`
    (`evidence/1903/15-myfile-progress.txt`). A file with no level, a
    level not closed by walls, or mismatched box/goal counts gives a
    one-line error naming file and level, exit 1, never a panic
    (NOTES.md M6; re-run at release prep, NOTES.md [devops] 2026-12-16):

        ./qwenban solve /tmp/empty.xsb
        qwenban: /tmp/empty.xsb: no levels in file

14. Run the checks yourself: `./verify.sh` (build, vet, test, gofmt) and
    one script per acceptance milestone, `sh checks/m1.sh` through
    `sh checks/m7.sh` plus `sh checks/g2-m1.sh` through
    `sh checks/g2-m7.sh` (CHECKS.md). All passed when the goal was
    built (NOTES.md).

15. Quit (GOAL.md "Success looks like" 4 — how to quit). From a level,
    press Esc to go back to the list, then `q`: the game exits and the
    terminal is exactly as it was before — cursor shown, screen
    restored, shell answers (`q` also quits straight from the list, and
    so does Esc there). Verified by tmux: the prior shell screen stays
    intact (`M6-PREFILL` still there, NOTES.md M6); the 0.2.0 play test's
    raw pty recording shows the terminal restored on quit (`?25h ?1049l`,
    NOTES.md `[ux] 1216-1903`), as does the 0.1.0 play test's (alt-screen
    exit and cursor restore on quit, NOTES.md `[ux] First play`).
    Resizing
    the terminal window while playing redraws the board in place
    (NOTES.md M6: 80x24 → 80x13 re-anchored, status line on row 13;
    `sh checks/m6.sh` covers it).
