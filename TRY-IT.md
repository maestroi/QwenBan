# TRY-IT — check qwenban yourself

A person's guide to checking this goal — the solver, hints, your own level files and
progress — with the exact keys or commands and what you should see. Every step was run
on this tree in a fresh clone (`git clone . $(mktemp -d)`); the output quoted here is
real. Screens marked `≈` match the play-test evidence in
`.git/openloop-evidence/ux/` (file named); the rest are from this guide's own runs.

## What to install

- Go 1.27 (`go version` → `go1.27.0 linux/amd64`), or the release tarball
  `qwenban-linux-amd64.tar.gz` from the GitHub Release for `v0.2.0` (README → Install).
- This repo (a clone or a checkout) and any terminal.

## Build

1. `cd` to the repo and build:

   ```sh
   go build -o qwenban .
   ```

   No output on success.

2. `./qwenban --version` → `dev` (a release build is stamped with its tag's version).

## 1. Nothing breaks (Success #1)

3. `./verify.sh` → `verify.sh: OK` (empty `gofmt -l`, `go vet`, build, all tests pass).

4. `go test ./internal/levels/ -v` →

   ```
   --- PASS: TestAllMatchPinnedBoxobanFile (0.00s)
   --- PASS: TestLevelShape (0.00s)
   PASS
   ```

   All 100 embedded levels equal puzzles `; 0`–`; 99` of the pinned Boxoban
   `unfiltered/test/000.txt` row for row (against the vendored copy, offline).

5. `./qwenban` → the level list (≈ `1216-1208-First-play-a-fresh-tester/01-list-start.txt`):

   ```
   qwenban - Boxoban levels 1-100

   >   1
       2
       3
       ...
      36

   Enter play   arrows/W/S move   q quit
   ```

6. Press `Enter` → `Level 1/100  moves 0  pushes 0` and the board below
   (≈ `M3-1216-1335-First-play-a-fresh-tester/09-l1-start.txt`):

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
   ```

7. Type the level-1 solution, 23 moves (`wwwwsssdwwwwdsdwawaaasd`; the arrow keys
   `↑ ↑ ↑ ↑ ↓ ↓ ↓ → ↑ ↑ ↑ ↑ → ↓ → ↑ ← ↑ ← ← ← ↓ →` do the same). After the first `w`
   the status line reads `moves 1  pushes 1`; a move into a wall counts nothing. After
   the last `d` the status line reads
   `Solved in 23 moves, 15 pushes. Enter: next level`
   (≈ `M3-1216-1335-First-play-a-fresh-tester/10-l1-solved.txt`).

8. Press `u` → `Level 1/100  moves 22  pushes 14` and the box is back off its goal
   (my run's capture; the undo of a push undoes with the box); press `d` again →
   the solved line again; press `Enter` → `Level 2/100  moves 0  pushes 0`
   (≈ `M3-1216-1335-First-play-a-fresh-tester/11-l2.txt`).

9. Headless playback, no terminal needed (real output):

   ```sh
   $ ./qwenban --headless --level 1 --moves u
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
   $ echo $?
   0
   $ ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n 1
   solved
   $ ./qwenban --headless --level 1 --moves x
   qwenban: not a move: 'x' at position 1
   $ ./qwenban --level 0
   qwenban: level 0 out of range 1-100
   $ ./qwenban --nope
   qwenban: unknown flag "--nope"
   ```

   (the last two exit 1, one line each, never a panic.)

## 2. The solver solves the Boxoban sets (Success #2)

10. A tiny level and an unsolvable one:

    ```sh
    $ printf '#####\n#@$.#\n#####\n' > wiki.xsb
    $ ./qwenban solve wiki.xsb
    R
    $ echo $?
    0
    $ printf '######\n#$   #\n#@  .#\n######\n' > dead.xsb
    $ ./qwenban solve dead.xsb
    no solution
    $ echo $?
    1
    ```

11. Both vendored sets — the first ten puzzles of each, each in its own `.xsb`, solved
    and every solution replayed:

    ```sh
    mkdir -p bx/000 bx/hard-000
    for set in 000 hard-000; do
      awk -v out="bx/$set" 'BEGIN { p = -1; cnt = 0 }
        /^; / { next } $0 == "" { cnt = 0; next }
        cnt == 0 && p < 10 { p++ } cnt < 10 && p < 10 { print > sprintf("%s/p%02d.xsb", out, p); cnt++ }
      ' "internal/levels/testdata/$set.txt"
      for f in bx/$set/p*.xsb; do
        sol=$(./qwenban solve "$f")
        ./qwenban play "$f" --level 1 --moves "$sol" --headless | tail -n 1
      done
    done
    ```

    Every puzzle prints one line of `l u r d` (upper case = push) and every replay
    ends with `solved` — twenty times. Real samples from my run:

    ```
    p00.xsb (unfiltered): UUUruuuRlddrUUddldlUUruLLdrddddrUUU -> solved
    p00.xsb (hard):       UUddLLrruuLrddlluUruuruulDDrDDllddrrUUUUluurDldDrdddlluuRuuurD -> solved
    ```

    The check itself: `sh checks/m3.sh` → `m3: OK`.

12. Hard puzzles in milliseconds:

    ```sh
    $ awk '/^; /{next} $0==""{exit} {print}' internal/levels/testdata/hard-000.txt > hard0.xsb
    $ time ./qwenban solve hard0.xsb
    UUddLLrruuLrddlluUruuruulDDrDDllddrrUUUUluurDldDrdddlluuRuuurD

    real	0m0.005s
    ```

## 3. Hints lead you out (Success #3)

13. `./qwenban --level 1`, press `h` → the status line names the push and the board
    marks that box `&` (≈ `M5-1216-1345-Play-with-hints-a-fresh/06-hint-fresh.txt`):

    ```
    hint: push the box at row 8, column 6 up

    ##########
    ###    . #
    ## .   $.#
    ##    .$ #
    #####    #
    ####   ###
    ##### $###
    #####& ###
    #####@####
    ##########
    ```

    (rows and columns count from 1, top left.)

14. Walk to the marked box and push it in the named direction; the hint clears on the
    next move and `h` again recomputes from the current position (after one `w`:
    `hint: push the box at row 7, column 6 up`). Following the hints solves level 1 in
    35 moves, 13 pushes — the solver's own route (verified step by step by
    `checks/m4.sh`, 85 steps, green).

15. A wrong push that kills the level: press `r` to restart, type `wwwwwwswdwaa`,
    press `h` →

    ```
    no solution from here: u undo, r restart
    ```

    (real screen from my run; `u` undoes the killing push.)

16. After a wrong-but-solvable push `h` still leads to a solution
    (≈ `M5-1216-1345-Play-with-hints-a-fresh/13-hint-still-leads.txt`;
    `checks/m4.sh` solves on from such a position in 37 moves, 13 pushes).

## 4. Your own files, and progress (Success #4)

17. Make the two files — the Sokoban Wiki example and a 20×10 room with eight boxes:

    ```sh
    printf '#####\n#@$.#\n#####\n' > wiki.xsb
    cat > room.xsb <<'ROWS'
    ; 0
    ####################
    #                  #
    #  $  $  $  $      #
    #  .  .  .  .      #
    #                  #
    #                  #
    #  $  $  $  $      #
    #  .  .  .  .      #
    #         @        #
    ####################
    ROWS
    ```

    `./qwenban play room.xsb` → the list titled `qwenban - room.xsb`, numbered from 1
    (only the file's own levels — no phantom numbers), Enter → `Level 1/1  moves 0
    pushes 0` and the board is the file's rows. The `; N` header is a Boxoban-style
    title; a file without one works the same.

18. Type the solver's own route (`./qwenban solve room.xsb` prints
    `uuuuuuulllllllDurrrDurrrDurrrDldddllllllllDurrrDurrrDurrrD`; as keys, `l u r d`
    → `w a s d`):

    `wwwwwwwaaaaaaaswdddswdddswdddsasssaaaaaaaaswdddswdddswddds`

    → `Solved in 58 moves, 8 pushes. Enter: next level` (real output from my run).

19. Progress marks: solve built-in level 1 (step 7's keys), press `Esc` → the list
    marks it:

    ```
    >   1  ✓ best 23 moves
    ```

    Press `q`, start `./qwenban` again → the mark is still there (≈
    `M7-1216-1404-re-check-a-fresh-tester/08-builtin-list.txt`; my run used a fresh
    `XDG_DATA_HOME` both sessions, and `checks/m6.sh` verifies the whole flow).

20. Where progress lives: `ls ${XDG_DATA_HOME:-$HOME/.local/share}/qwenban/` →
    `builtin.json` for the built-ins; a played file adds `file-<hash>.json` (the hash
    of the file's path). A missing or unreadable file simply means nothing solved yet.

## Bad files error cleanly

21. Each gives one line naming file and level, exit code 1, never a panic (real
    output):

    ```sh
    $ : > empty.xsb
    $ ./qwenban solve empty.xsb
    qwenban: empty.xsb: no levels in file
    $ printf '#####\n#@$. \n#####\n' > open.xsb
    $ ./qwenban play open.xsb
    qwenban: open.xsb: level 1: not closed by walls
    $ printf '######\n#@ $ #\n#    #\n######\n' > mismatch.xsb
    $ ./qwenban solve mismatch.xsb
    qwenban: mismatch.xsb: level 1: 1 boxes, 0 goals
    ```

## Quit

22. `q` quits from anywhere (from a level, `Esc` first goes back to the list). The
    terminal is left exactly as it was: cursor shown, screen restored — `echo ok`
    answers.
