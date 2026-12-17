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
   qwenban 0.1.0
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

For the automated proof of every milestone, run `sh checks/m1.sh` …
`sh checks/m8.sh` (see CHECKS.md), and `./verify.sh` for the repo gate.