# TRY-IT — check qwenban yourself

Numbered steps; follow them in order. Every output below is real:
terminal screens from play runs (`openloop play`, 100x40) whose saved
screens live in `.git/openloop-evidence/ux/` (named per step), and
command output from runs on this tree (tmux sessions and the commands
themselves, 2026-12-17). The steps cover GOAL.md's "Success looks
like" outcomes 1–4.

## Install — one of the two

- Build from source (needs Go 1.27): `go build -o qwenban .` at the
  repo root — no output on success.
- Or download `qwenban-linux-amd64.tar.gz` from the repo's Releases
  page (the `v*` tag for the current version), unpack it, and use
  `./qwenban-linux-amd64` where the steps say `./qwenban`.

1. Version:

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.2.0
   ```

2. Bad input is a one-line error, exit 1, never a panic:

   ```sh
   ./qwenban --level 0; echo $?
   ./qwenban --level 101; echo $?
   ./qwenban --bogus; echo $?
   ```

   ```
   qwenban: level 0 out of range (1-100)
   1
   qwenban: level 101 out of range (1-100)
   1
   qwenban: unknown flag --bogus
   1
   ```

3. Open the level list: `./qwenban`. You should see levels 1–100 in a
   grid with `[  1]` bracketed and the hint line (screen:
   `.git/openloop-evidence/ux/1217-1111-re-check-per-frame-full/01-start.txt`):

   ```
   qwenban - levels 1-100

   [  1]     2      3      4      5      6      7      8      9     10
     11     12     13     14     15     16     17     18     19     20
     21     22     23     24     25     26     27     28     29     30
     31     32     33     34     35     36     37     38     39     40
     41     42     43     44     45     46     47     48     49     50
     51     52     53     54     55     56     57     58     59     60
     61     62     63     64     65     66     67     68     69     70
     71     72     73     74     75     76     77     78     79     80
     81     82     83     84     85     86     87     88     89     90
     91     92     93     94     95     96     97     98     99    100

   arrows/W-S select  Enter play  q/Esc quit
   ```

4. Move the selection: `Down` jumps to `[ 11]`, `w` back to `[  1]`,
   `s` to `[ 11]` (screen:
   `.git/openloop-evidence/ux/1217-1106-First-play-a-fresh-tester/03-after-down.txt`).
   `Enter` on a selection opens that level: on `[ 11]` it reads
   `Level 11/100  moves 0  pushes 0`. Press `q`: the game exits and
   the terminal is exactly as before (cursor back, screen restored).

5. Back on the list (restart the game), press `Enter` on `[  1]` —
   level 1 opens from the list (Success 1). Board of Boxoban puzzle 0,
   status and hints (screen:
   `.git/openloop-evidence/ux/1217-1111-re-check-per-frame-full/02-level1.txt`):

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

6. Push, blocked move, undo, restart — the counters follow the moves
   (Success 1; screens `03-after-up-push.txt`, `04-after-undo.txt`,
   `05-after-restart.txt` in the first-play directory):

   - `Up Up`: the box in front is pushed up twice — `moves 2  pushes 2`.
   - `Left` (a wall): nothing happens, still `moves 2  pushes 2`.
   - `u`: the last push is undone with its box — `moves 1  pushes 1`.
   - `r`: back to `moves 0  pushes 0`.

7. Solve level 1 with the arrow keys, then undo and redo the last push
   (Success 1). The Boxoban puzzle 0 solution
   `UUUUdddrUUUURdrUlULLLdR` (upper case = push) as arrows:

   `Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right`

   After the last `Right` the line reads (screen:
   `.../1217-1111-re-check-per-frame-full/03-solved.txt`):

   ```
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

   Level 1/100  moves 23  pushes 15
   Solved in 23 moves, 15 pushes. Enter: next level
   ```

   Now press `u`: the solved line goes, counters read
   `moves 22  pushes 14`. Press `Right` (the last move) again: the
   solved line returns with `moves 23  pushes 15` — the counters match
   the moves made. (Run 2026-12-17 with `openloop play`: 9 steps
   passed, exit 0.) `u` and `r` keep working here. Press `Enter`:
   level 2 opens (`Level 2/100  moves 0  pushes 0`, screen
   `04-level2.txt`); after level 100, `Enter` returns to the list.

8. Every built-in level is the Boxoban level it claims to be
   (Success 2): `go test ./...` passes — `internal/levels` diffs the
   shipped `boxoban.txt` row for row against the pinned
   `testdata/000.txt` (level N = puzzle N-1):

   ```
   ok  	qwenban	(cached)
   ok  	qwenban/internal/game	(cached)
   ok  	qwenban/internal/levels	(cached)
   ```

9. Headless, no terminal needed (Success 3) — the same solution on
   level 1 ends solved:

   ```sh
   ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
   ```

   ```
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

   A level that is not solved prints its board and `not solved`, exit
   0 — here level 50 with one `l`:

   ```sh
   ./qwenban --headless --level 50 --moves l; echo $?
   ```

   ```
   ##########
   ##########
   ##########
   #  #######
   #  #######
   # $ $.####
   # ..$ ####
   # $.@ ####
   #      ###
   ##########
   not solved
   0
   ```

   A letter that is no move is a one-line error, exit 1:

   ```sh
   ./qwenban --headless --level 1 --moves x; echo $?
   ```

   ```
   qwenban: invalid move "x" (want l u r d)
   1
   ```

10. Resize while playing (Success 4): with `./qwenban --level 1` open,
    resize the terminal (e.g. from 100x40 to 80x30) — the board is
    redrawn in place: the same 10 rows, no scrolling, no stale lines.
    (Run 2026-12-17 in tmux: `tmux resize-window -x 80 -y 30`, capture
    after — board and status identical to before the resize.)

11. Quit (Success 4): from a level, `q` exits at once (`Esc` goes back
    to the list; from the list, `q` or `Esc` quits). The terminal is
    left exactly as it was (run 2026-12-17 in tmux: text printed
    before the game, `MARKER-BEFORE`, is still on screen after `q`,
    and the prompt answers — `echo RESTORED-OK` prints `RESTORED-OK`).

## 0.2.0 — solver, hints, own level files, progress

The steps below cover the solver goal's outcomes, run on this tree
2026-12-17 (screens from `openloop play` runs, 100x40).

12. Solve the Sokoban Wiki example — one push, upper case:

    ```sh
    printf '#####\n#@$.#\n#####\n' > /tmp/l.xsb
    ./qwenban solve /tmp/l.xsb; echo $?
    ```

    ```
    R
    0
    ```

    The solution replays, in either case:

    ```sh
    ./qwenban --headless --file /tmp/l.xsb --level 1 --moves R | tail -1
    ./qwenban --headless --file /tmp/l.xsb --level 1 --moves r | tail -1
    ```

    ```
    solved
    solved
    ```

13. A level with no solution — one line, exit 1:

    ```sh
    printf '#######\n#$@   #\n#    .#\n#     #\n#######\n' > /tmp/dead.xsb
    ./qwenban solve /tmp/dead.xsb; echo $?
    ```

    ```
    no solution
    1
    ```

14. A hard Boxoban puzzle (first of the pinned `hard` test file), in
    milliseconds — not minutes:

    ```sh
    time ./qwenban solve /tmp/opencode/qwenban/tryit-hard0.xsb
    ```

    ```
    UdLLrruULrddlluUruurDuuulDDrdDllddrrUUUUluurDldDrdddlluuRuuurD

    real	0m0.003s
    ```

    and its solution replays on the level:

    ```sh
    ./qwenban --headless --file /tmp/opencode/qwenban/tryit-hard0.xsb \
      --level 1 --moves "$(./qwenban solve /tmp/opencode/qwenban/tryit-hard0.xsb)" | tail -1
    ```

    ```
    solved
    ```

15. Play your own file — the list is titled by the file name, numbered
    from 1 (screen: `openloop play` run 2026-12-17):

    ```
    qwenban - tryit.xsb - levels 1-1

    [    1]
    ```

    `Enter`, push right — solved:

    ```
    Level 1/1  moves 0  pushes 0
    ...
    Solved in 1 moves, 1 pushes. Enter: next level
    ```

16. Progress survives restart — quit (`q`), start `./qwenban play
    /tmp/opencode/qwenban/tryit.xsb` again: the same list marks the
    solved level and its best result (screen: `openloop play` run
    2026-12-17); the data is in `$XDG_DATA_HOME/qwenban/`:

    ```
    qwenban - tryit.xsb - levels 1-1

    [✓   1]
    ...
    best 1 moves
    arrows/W-S select  Enter play  q/Esc quit
    ```

17. A hint from a fresh level names the first push (row and column
    counted from 1, top left): in `./qwenban --level 1`, `h` shows

    ```
    hint: push the box at row 8, column 6 up
    ```

    with the box marked `&` on the board. After a wrong push `h` still
    leads to a solution — here the box was pushed right, away from the
    goal, and the hint names the push back (screen: `openloop play` run
    2026-12-17):

    ```
    ##########
    #        #
    #  . @&  #
    ##########
    ...
    Level 1/1  moves 5  pushes 1
    hint: push the box at row 3, column 7 left
    ```

18. A dead position says so (box in the corner, screen: `openloop play`
    run 2026-12-17):

    ```
    #######
    #$   @#
    #    .#
    #     #
    #######
    ...
    Level 1/1  moves 3  pushes 0
    no solution from here: u undo, r restart
    ```

19. Bad files error clearly — one line naming the file and the level,
    exit 1, never a panic:

    ```sh
    printf '\n' > /tmp/e.xsb
    ./qwenban solve /tmp/e.xsb; echo $?
    printf '######\n#@$.#.\n######\n' > /tmp/m.xsb
    ./qwenban solve /tmp/m.xsb; echo $?
    printf '#####\n#@$.#\n' > /tmp/o.xsb
    ./qwenban solve /tmp/o.xsb; echo $?
    ```

    ```
    qwenban: /tmp/e.xsb: no levels in the file
    1
    qwenban: /tmp/m.xsb: level 1: 1 boxes, 2 goals, want equal
    1
    qwenban: /tmp/o.xsb: level 1: not closed by walls
    1
    ```
