# TRY-IT — check this goal yourself, step by step

Every step below is a command or keys that was actually run and what
really came back — nothing from memory. Sources are named at each step:
the two play sessions of 2026-12-17 (screen captures under
`.git/openloop-evidence/ux/1217-0901-First-play-a-fresh-tester/` and
`.git/openloop-evidence/ux/1217-0922-re-check-fast-typed-keys/`,
summaries in NOTES.md), the checks under `checks/` (all re-run the day
this guide was rewritten), and the commands re-run for this guide (the
devops entry in NOTES.md). Steps 2–13 cover GOAL.md's "Success looks
like" outcome 1 (nothing breaks); 14–16 cover outcome 2 (the solver on
both Boxoban sets); 17 covers outcome 3 (hints); 18 covers outcome 4
(your own level files and progress).

## Build first

As the README says — build at the repo root (needs Go 1.27+), or
download the `qwenban-linux-amd64` binary from a GitHub Release and run
that instead of `./qwenban` everywhere below:

```sh
go build -o qwenban .
```

Then follow the numbered steps.

1. **See the version.**

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.2.0
   ```

   (re-run for this guide; the 0901 first-play session recorded the
   same line.)

2. **Open the level list.** Run `./qwenban`. The screen shows
   `qwenban — Boxoban levels 1-100` with the selection on level 1
   (matches `01-start.txt`, 0901 session; `01-start-list.txt`, 0922).
   If you have solved level 1 before, it shows `>   1  ✓  best 23
   moves` — that is the progress of step 18.

3. **Start level 1.** Press Enter. The board and status line read
   (matches `02-level1-moves0.txt`, 0922, and `03-level1.txt`, 0901):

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
   arrows/WASD move  u undo  r restart  Esc list  q quit  h hint
   ```

4. **Move and push — fast keys all land.** Press Up four times. The
   player walks up four rows pushing four boxes; the counters read
   `Level 1/100  moves 4  pushes 4` (matches
   `03-after-wwww-moves4.txt`, 0922 re-check: four keys typed at
   human-fast pace all landed). Walking into a wall counts nothing
   (`sh checks/m5.sh`, re-run: "Down/Left/Right into walls count
   nothing").

5. **Undo.** Press `u` once per move: the boxes come back and the
   counters return to `moves 0  pushes 0` (matches `06-undo2.txt`,
   0901; `sh checks/m6.sh`, re-run: "u undoes moves and pushes (box
   comes back)").

6. **Hint.** Press `h`: the board marks the box to push next with `H`
   (row 8 reads `#####H ###`) and the status line reads
   `hint: push the box at row 8, column 6 up` (matches `04-hint.txt`,
   0901; `sh checks/g2m4.sh`, re-run: "built-in level 1: h names row
   8, column 6 up (the solver's first push) and marks it").

7. **Restart.** Make one move (Up — the board reads `moves 1  pushes
   1`, matches `23-before-r.txt`), then press `r`: board and counters
   are back at the start (`moves 0  pushes 0`, matches
   `24-after-r.txt`; `sh checks/m6.sh`, re-run: "r restarts").

8. **Solve level 1.** Type the 23 keys up up up up down down down
   right up up up up right down right up left up left left left down
   right — the headless solution `UUUUdddrUUUURdrUlULLLdR` typed as
   arrows. The last box lands on its goal and the status line becomes
   `Solved in 23 moves, 15 pushes. Enter: next level` (`sh
   checks/m6.sh` waits for exactly that line after those keys; re-run,
   19 steps passed). Then `u` → `Level 1/100  moves 22  pushes 14`
   with the box off its goal again, and Right re-pushes it to the
   solved line (`sh checks/m6.sh`, re-run; NOTES.md qa and solo
   entries). Another way the 0901 tester solved it: replay the
   solver's output for the level as arrows → `Solved in 32 moves, 13
   pushes. Enter: next level` (matches `18-solved.txt`).

9. **Next level, then back.** Press Enter: level 2 opens (its board is
   `19-level2.txt`, 0901). Press Esc: back on the list, selection kept
   (matches `04-after-escape-list.txt`, 0922; `sh checks/m4.sh` and
   `m7.sh`: Esc goes back to the list, Enter starts the next level).

10. **Headless, no terminal.** Play level 1 with the solution letters
    (upper case = push; lower case works too):

    ```sh
    ./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
    ```

    prints the final board (the four `*` on their goals) and ends with
    `solved`, exit code 0 (re-run for this guide). With no moves it
    prints the start board and `not solved`:

    ```sh
    ./qwenban --headless --level 1 --moves ''
    ```

    (re-run for this guide.)

11. **Errors, one line each, exit code 1** (all three re-run for this
    guide):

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

12. **The levels are the Boxoban ones.** Run the level check; it diffs
    the shipped levels against puzzles 0–99 of the pinned
    `unfiltered/test/000.txt` (REFERENCES.md) and compares the game's
    own drawing of levels 1 and 100. Real output (re-run):

    ```sh
    sh checks/m2.sh
    ```

    ```
    m2: levels/boxoban000.txt = puzzles 0-99 of the pinned 000.txt, row for row (100 headers)
    m2: level 1 drawn == puzzle 0 rows
    m2: level 100 drawn == puzzle 99 rows
    m2: OK
    ```

13. **Resize.** With a level open, make your terminal window smaller:
    the board and the status line redraw in place at the new size,
    nothing scrolls or garbles (`sh checks/m5.sh`, re-run: tmux resize
    100x40 → 60x20, "board and status line redrawn in place").

Outcome 1 — "every existing check keeps passing" — is the set
`sh checks/m1.sh` … `sh checks/m8.sh`: all pass on this tree (NOTES.md
qa entry, 2026-12-17).

14. **Solve a level file** (outcome 2). The solver reads the first
    level of a standard Sokoban file and prints one line of `l u r d`
    letters, upper case where a box is pushed. A hard Boxoban puzzle
    (the committed `testdata/hard-p*.xsb` fixtures):

    ```sh
    ./qwenban solve testdata/hard-p0.xsb; echo $?
    # UUddLLrruuLrddlluUruurDuuulDDrdDllddrrUUUUlDrdddlluuRuuuurDD
    # 0
    ```

    (re-run for this guide.) The slowest of the ten hard fixtures
    solves in well under a second — `time ./qwenban solve
    testdata/hard-p5.xsb` → `real 0m0.077s` (re-run for this guide).
    Replay a solution on a file level headlessly with `--file`:

    ```sh
    ./qwenban --headless --file testdata/unfiltered-p0.xsb --level 1 \
      --moves "$(./qwenban solve testdata/unfiltered-p0.xsb)" | tail -1
    # solved
    ```

    (re-run for this guide.)

15. **The first ten of both Boxoban sets.** Run the loop over the
    committed fixtures — each solution solved, replayed on its own
    level, `solved` (re-run for this guide; 20 lines, one per
    fixture):

    ```sh
    for f in testdata/unfiltered-p*.xsb testdata/hard-p*.xsb; do
      ./qwenban --headless --file "$f" --level 1 --moves "$(./qwenban solve "$f")" | tail -1
    done
    ```

    The check does the same for the hard set, timed: `sh
    checks/g2m3.sh` (re-run) ends

    ```
    g2m3: all ten solved and replayed in 0.1s total
    g2m3: OK
    ```

16. **No solution.** A box walled into a corner (`####` / `#$ #` /
    `#@.#` / `####` in `dead.xsb`) cannot be solved:

    ```sh
    ./qwenban solve dead.xsb; echo $?
    # no solution
    # 1
    ```

    (re-run for this guide; `sh checks/g2m2.sh` asserts the same.)

17. **Hints lead to the solution** (outcome 3). Make the Sokoban Wiki
    example as `wiki.xsb`:

    ```
    #####
    #@$.#
    #####
    ```

    `./qwenban solve wiki.xsb` prints `R` — one push right (re-run for
    this guide). `./qwenban play wiki.xsb` opens the list titled by
    the file, `qwenban — wiki.xsb levels 1-1`, numbered from 1 (`sh
    checks/g2m5.sh` waits for exactly that title; re-run;
    `21-file-list.txt` shows the same shape). Press Enter, then `h`:
    the board reads `#@H.#` and the status line
    `hint: push the box at row 2, column 3 right` (`sh checks/g2m4.sh`,
    re-run: "wiki level: h names the push solve prints (row 2, column
    3 right) and marks the box H"; the NOTES.md solo entry recorded
    the same screen). After your own moves and after a wrong push
    (undone) `h` still names a push, and in a dead position the status
    line reads `no solution from here: u undo, r restart` (`sh
    checks/g2m4.sh`, re-run: both lines above).

18. **Play your own file; progress survives a restart** (outcome 4).
    On the wiki level press Right: the box lands on the goal —
    `Solved in 1 moves, 1 pushes. Enter: next level` (matches
    `22-file-solved.txt`, 0901, which shows exactly this screen).
    Quit (step 20) and run `./qwenban play wiki.xsb` again: the mark
    survived the restart — `>   1  ✓  best 1 moves` (NOTES.md solo
    entry; `sh checks/g2m6.sh`, re-run: "solve, quit, relaunch -> ✓
    best 1 moves", store `wiki.xsb-532c6b5a.json` under
    `$XDG_DATA_HOME/qwenban/`, and the default path
    `~/.local/share/qwenban/` holds `boxoban000.json` for the built-in
    set, `✓ best 23 moves` after its restart). The 20×10 eight-box
    level of outcome 4 is played by `sh checks/g2m5.sh` (re-run):
    "eight.xsb (20x10, eight boxes) plays and its solution replays
    solved".

19. **Bad files, one line each, exit code 1** — from `solve` and from
    `play` alike (all re-run for this guide):

    ```sh
    ./qwenban solve empty.xsb; echo $?
    # qwenban: empty.xsb: no levels
    # 1
    ./qwenban play openclose.xsb; echo $?
    # qwenban: openclose.xsb: level 1: not closed by walls
    # 1
    ./qwenban solve counts.xsb; echo $?
    # qwenban: counts.xsb: level 1: 1 boxes, 2 goals
    # 1
    ```

20. **Quit — how to leave the game.** From a level press Esc: you are
    back on the level list (matches `04-after-escape-list.txt`, 0922).
    Then press `q`: the game exits, the terminal is left exactly as it
    was and the shell prompt answers (0922 session: the play script
    reached `ended` and the shell answered; `sh checks/m4.sh`: q and
    Esc both quit leaving the terminal as found). From the list, `q`
    quits the same way. That is how to quit.

For the automated proof of every milestone, run `sh checks/m1.sh` …
`sh checks/m8.sh` (goal 1) and `sh checks/g2m1.sh` … `sh checks/g2m8.sh`
(goal 2, see CHECKS.md), and `./verify.sh` for the repo gate — all pass
on this tree (NOTES.md qa entry, 2026-12-17).
