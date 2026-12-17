# TRY-IT — a play session, step by step

Every step below is exactly what was run (or pressed) and what really
came back, and nothing from memory. Sources: the first-play session of
2026-12-17 (screenshots and recording in
`.git/openloop-evidence/ux/1217-0218-First-play-a-fresh-tester/`,
summary in NOTES.md), the checks in `checks/`, and commands re-run for
this guide (the resize run in step 12, in a private tmux server — see
the devops entry in NOTES.md). Build first, as the README says:

```sh
go build -o qwenban .
```

1. **See the version.**

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.2.0
   ```

2. **Open the level list.** Run `./qwenban`. The screen shows levels
   1–100 with the selection on level 1 (matches screenshot
   `02-list.png`):

   ```
   qwenban — Boxoban levels 1-100
   up/down/W/S move  Enter start  q quit

   >   1
       2
       3
   ...
    100
   ```

3. **Move the selection and start a level.** Press Down twice, then
   Enter (level 3 starts; the board below is the level's rows, also
   what headless prints for level 3 with no moves):

   ```
   ##########
   #####. ###
   #####.   #
   #####  $ #
   ##### $###
   ##### .# #
   ###   $  #
   ###    $@#
   ##     .##
   ##########

   Level 3/100  moves 0  pushes 0
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

4. **Back to the list and onto level 1.** Press Esc (back to the list,
   selection kept), then Up twice and Enter — level 1 opens:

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

5. **Push a box.** Press Up: the player walks into the box above and
   pushes it up one square; the counters go to 1 move, 1 push (the
   first play pushed a box the same way — `05-after-right.png`,
   `moves 1  pushes 1`). Walking into a wall (e.g. Down from the
   start) counts nothing.

6. **Undo it.** Press `u`: the box comes back and the counters return
   to 0/0 (`07-after-undo.png`).

7. **Solve level 1.** Press Up Up Up Up Down Down Down Right Up Up Up
   Up Right Down Right Up Left Up Left Left Left Down Right (23 keys).
   The last box lands on its goal and the status line becomes (matches
   `21-level1-solved.png` row for row):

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

   Solved in 23 moves, 15 pushes. Enter: next level
   ```

8. **Undo and re-push after solving.** Press `u`: the solved line goes
   back to `Level 1/100  moves 22  pushes 14` and the box is off its
   goal again. Press Right: `Solved in 23 moves, 15 pushes. Enter: next
   level` returns. (Both recorded in NOTES.md, 2026-12-17.)

9. **Headless, no terminal.** Play level 1 with the solution letters
   (upper case = push; lower case works too):

   ```sh
   ./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
   ```

   prints the final board and ends with:

   ```
   ##### ####
   ##########
   solved
   ```

   With no moves it prints the start board and `not solved`:

   ```sh
   ./qwenban --headless --level 1 --moves ''
   ```

10. **Errors, one line each, exit code 1.**

    ```sh
    ./qwenban --level 101; echo $?
    # qwenban: level 101 out of range 1-100
    # 1
    ./qwenban --bogus; echo $?
    # qwenban: unknown flag "--bogus"
    # 1
    ./qwenban --headless --level 1 --moves x; echo $?
    # qwenban: bad move letter "x"
    # 1
    ```

11. **The levels are the Boxoban ones.** Run the level check; it diffs
    the shipped levels against puzzles 0–99 of the pinned
    `unfiltered/test/000.txt` (REFERENCES.md) and compares the game's
    own drawing of levels 1 and 100. Real output:

    ```sh
    sh checks/m2.sh
    ```

    ```
    m2: levels/boxoban000.txt = puzzles 0-99 of the pinned 000.txt, row for row (100 headers)
    m2: level 1 drawn == puzzle 0 rows
    m2: level 100 drawn == puzzle 99 rows
    m2: OK
    ```

12. **Resize, then quit.** The game from step 8 is still open on solved
    level 1. Resize your terminal window smaller: the board and status
    line redraw in place at the new size, nothing scrolls or garbles
    (verified with `tmux resize-window` to 60x24; the capture still
    shows the full board and `Level 1/100  moves 0  pushes 0` — see the
    devops entry in NOTES.md).

    Now quit: press Enter (level 2 opens), Esc (back to the list), then
    `q`. The game exits and the shell prompt answers as before — cursor
    shown, screen restored (`19-restored.txt` ends `play-exit-0` and
    the shell answers `play-42`; my resize run exited 0 and answered
    `restored-42`). That is how to quit, from a level or from the list.

## What 0.2.0 adds

Steps 13–17 were run for this release (2026-12-17); the outputs below
are what really came back. Step 1 above was re-run and prints the new
version.

13. **Solve a level file.** The solver reads the first level of a
    standard Sokoban file and prints one line of `l u r d` letters,
    upper case where a box is pushed. A hard Boxoban puzzle (the
    committed `testdata/hard-p*.xsb` fixtures):

    ```sh
    ./qwenban solve testdata/hard-p0.xsb; echo $?
    # UUddLLrruuLrddlluUruurDuuulDDrdDllddrrUUUUlDrdddlluuRuuuurDD
    # 0
    ```

    The slowest of the ten hard fixtures solves in 0.06s (`time
    ./qwenban solve testdata/hard-p5.xsb` → `real 0m0.062s`). Replay a
    solution on a file level headlessly with `--file`:

    ```sh
    ./qwenban --headless --file testdata/unfiltered-p0.xsb --level 1 \
      --moves "$(./qwenban solve testdata/unfiltered-p0.xsb)" | tail -1
    # solved
    ```

14. **No solution.** A box walled in on a corner (`####` / `#$ #` /
    `#@.#` / `####`) cannot be solved:

    ```sh
    ./qwenban solve dead.xsb; echo $?
    # no solution
    # 1
    ```

15. **Hints.** In play, `h` marks the box to push next (`H` on the
    board) and names the push. On the one-box file `#####` / `#@$.#` /
    `#####` (the Sokoban Wiki's example):

    ```
    #####
    #@H.#

    hint: push the box at row 2, column 3 right
    ```

    which is exactly what `./qwenban solve wiki.xsb` prints (`R`, one
    push right). After a wrong push `h` still leads to a solution; in a
    dead position the status line reads
    `no solution from here: u undo, r restart`.

16. **Play your own file, keep progress.** `./qwenban play wiki.xsb`
    opens the list titled by the file name, numbered from 1:

    ```
    qwenban — wiki.xsb levels 1-1

    >   1
    ```

    Solve it, quit, run `play wiki.xsb` again: the mark survived the
    restart (`✓` with the best result), and the data lives under
    `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`):

    ```
    >   1  ✓  best 1 moves
    ```

    (`ls $XDG_DATA_HOME/qwenban/` shows the store, e.g.
    `wiki.xsb-8cd6c1ba.json`; the built-in set is `boxoban000.json`.)

17. **Bad files, one line each, exit code 1** — from `solve` and from
    `play` alike:

    ```sh
    ./qwenban solve empty.xsb; echo $?
    # qwenban: empty.xsb: no levels
    # 1
    ./qwenban play openclose.xsb; echo $?
    # qwenban: openclose.xsb: level 1: not closed by walls
    # 1
    ```

For the automated proof of every milestone, run `sh checks/m1.sh` …
`sh checks/m8.sh` (goal 1) and `sh checks/g2m1.sh` … `sh checks/g2m8.sh`
(goal 2, see CHECKS.md), and `./verify.sh` for the repo gate.