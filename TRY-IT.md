# TRY-IT — check qwenban yourself

Numbered steps; follow them in order. Every output below is real:
terminal screens from play runs (`openloop play`, 100x40) whose saved
screens live in `.git/openloop-evidence/ux/` (named per step), command
output from runs on this tree (tmux sessions and the commands
themselves, 2026-12-17), and the acceptance checks that ran the same
scenarios today (`checks/s2.sh`, `checks/s5.sh`, `checks/s6.sh`, all
exit 0; the 0.2.0 steps were re-run 2026-12-17 in a fresh clone). The
steps cover GOAL.md's "Success looks like" outcomes 1–4.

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

The steps below cover the solver goal's outcomes (GOAL.md "Success
looks like" 2–4). Sources: `checks/s2.sh`, `s5.sh`, `s6.sh` (all exit 0
on this tree 2026-12-17) and re-runs of the same scenarios in a fresh
clone on 2026-12-17; screens from `openloop play` runs, 100x40.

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

14. A hard Boxoban puzzle — milliseconds, not minutes (Success 2). The
    repo pins the first ten hard puzzles; `solve` reads the file's first
    level (puzzle 0):

    ```sh
    time ./qwenban solve internal/levels/testdata/hard000.txt
    ```

    ```
    UdLLrruULrddlluUruurDuuulDDrdDllddrrUUUUluurDldDrdddlluuRuuurD

    real	0m0.002s
    ```

    (Real run 2026-12-17 in a fresh clone; the solo run of 2026-12-17
    measured the first ten hard puzzles at 0.6–8.4 ms each, NOTES.md.)
    The solution replays on the level:

    ```sh
    ./qwenban --headless --file internal/levels/testdata/hard000.txt \
      --level 1 --moves "$(./qwenban solve internal/levels/testdata/hard000.txt)" | tail -1
    ```

    ```
    solved
    ```

15. The first ten of each set, each in its own `.xsb` file, each solved
    in seconds and its solution replayed (Success 2, GOAL.md):

    ```sh
    tmp=$(mktemp -d)
    awk '{if(/^; /){n++; if(n>10) exit} print}' internal/levels/testdata/000.txt |
      awk -v d="$tmp" '/^; / {n++; if(n>10) exit; f=sprintf("%s/u%d.xsb", d, n-1); next} f != "" {print > f}'
    awk '{if(/^; /){n++; if(n>10) exit} print}' internal/levels/testdata/hard000.txt |
      awk -v d="$tmp" '/^; / {n++; if(n>10) exit; f=sprintf("%s/h%d.xsb", d, n-1); next} f != "" {print > f}'
    for i in $(seq 0 9); do
      sol=$(./qwenban solve "$tmp/u$i.xsb")
      ./qwenban --headless --level $((i+1)) --moves "$sol" | tail -1
    done
    for i in $(seq 0 9); do
      sol=$(./qwenban solve "$tmp/h$i.xsb")
      ./qwenban --headless --file "$tmp/h$i.xsb" --level 1 --moves "$sol" | tail -1
    done
    ```

    Twenty lines of `solved`, one per puzzle. Real run 2026-12-17:
    every puzzle solved in 2–12 ms (per-puzzle timings
    `unfiltered 0: 3ms ... unfiltered 9: 3ms`, `hard 0: 2ms ...
    hard 9: 7ms`) and every replay ended `solved`. (The same three of
    each set run in CI, `.github/workflows/ci.yml` "solver outcomes".)

16. Play your own file — the list is titled by the file name, numbered
    from 1 (Success 4):

    ```sh
    ./qwenban play /tmp/l.xsb    # the file from step 12
    ```

    ```
    qwenban - l.xsb - levels 1-1

    [    1]

    arrows/W-S select  Enter play  q/Esc quit
    ```

    (A two-level file lists the same way — screen
    `.git/openloop-evidence/ux/1217-1131-First-play-a-fresh-tester/07-file-list.txt`.)
    `Enter` opens the level (`Level 1/1  moves 0  pushes 0`, screen
    `08-file-level1.txt`); push right — `Solved in 1 moves, 1 pushes.
    Enter: next level` (screen `09-solved.txt`). Real run 2026-12-17:
    7 play steps, exit 0; `checks/s2.sh` ran the same today.

17. Progress survives a restart of the program (Success 4): quit (`q`),
    start the same command again — the list marks the solved level and
    its best result:

    ```
    qwenban - l.xsb - levels 1-1

    [✓   1]

    best 1 moves
    arrows/W-S select  Enter play  q/Esc quit
    ```

    (Same marks as screen
    `.../1217-1131-First-play-a-fresh-tester/13-progress-after-restart.txt`.)
    The data is in `$XDG_DATA_HOME/qwenban/` (default
    `~/.local/share/qwenban/`), one file per played set — `ls
    ~/.local/share/qwenban/` lists `l.xsb` among them (real listing
    2026-12-17). Real run 2026-12-17: 5 play steps, exit 0;
    `checks/s6.sh` ran the same today, incl. a fresh `XDG_DATA_HOME`
    starting unmarked.

18. A level of 20×10 with eight boxes plays (Success 4):

    ```sh
    cat > /tmp/big.sok <<'EOF'
    ####################
    #                  #
    #  $  $  $  $      #
    #                  #
    #   .  .  .  .     #
    #                  #
    #  $  $  $  $      #
    #                  #
    #   .  .  .  .  @  #
    ####################
    EOF
    ./qwenban play /tmp/big.sok
    ```

    List `qwenban - big.sok - levels 1-1`; `Enter` opens a 20-wide
    board (`Level 1/1  moves 0  pushes 0`); `Left` walks one square —
    `moves 1  pushes 0`. Real run 2026-12-17: 8 play steps, exit 0;
    `checks/s2.sh` ran the same today (the level is made there).

19. Hints (Success 3): in `./qwenban --level 1`, press `h` — the board
    marks the box to push (`&`) and the status line names the push, rows
    and columns from 1 at the top left:

    ```
    Level 1/100  moves 0  pushes 0
    hint: push the box at row 8, column 6 up
    ```

    (Real screen 2026-12-17; `checks/s5.sh` waits for the same line.
    After two `Up`s the hint moves with the box: `hint: push the box at
    row 6, column 6 up`, screen
    `.../1217-1131-First-play-a-fresh-tester/04-hint.txt`.)

    After a wrong push `h` still leads to a solution if one exists:

    ```sh
    printf '##########\n#@       #\n#  . $   #\n##########\n' > /tmp/mid.xsb
    ./qwenban play /tmp/mid.xsb
    ```

    `Enter`, then `Right Right Right Down Right` — the box goes right,
    away from the goal (`moves 5  pushes 1`); `h`:

    ```
    ##########
    #        #
    #  . @&  #
    ##########

    Level 1/1  moves 5  pushes 1
    hint: push the box at row 3, column 7 left
    ```

    (Real screen captured 2026-12-17; `checks/s5.sh` runs the same and
    follows the hints push by push to `Solved in 12 moves, 4 pushes`.)

20. A position that cannot be solved any more says so (Success 3):

    ```sh
    printf '#######\n#@$ . #\n#     #\n#######\n' > /tmp/dead.xsb
    ./qwenban play /tmp/dead.xsb
    ```

    `Enter`, then `Right Right Right` — the box ends against the top
    wall; `h`:

    ```
    #######
    #   +$#
    #     #
    #######

    Level 1/1  moves 3  pushes 3
    no solution from here: u undo, r restart
    ```

    (Real screen captured 2026-12-17; `checks/s5.sh` runs the same and
    shows `u` clearing the line.)

21. Bad files error clearly — one line naming the file and the level,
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

    (Real output 2026-12-17 in a fresh clone; `checks/s7.sh` and the ux
    run of 2026-12-17, screen `12-error-bad-file.txt`, agree.)

22. Quit: in a level press `q` — the game exits at once; on a level
    list `q` or `Esc` quits (`Esc` from a level goes back to the list).
    The terminal is left exactly as it was: every play run above ends
    with `q` (`ended`, exit 0), and step 11's tmux check shows text
    printed before the game still on screen after `q`.
