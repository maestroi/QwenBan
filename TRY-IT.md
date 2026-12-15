# TRY-IT — check qwenban yourself

A guide for a person to verify GOAL.md's four "Success looks like" outcomes
with their own eyes and keyboard. Every step below was run on 2026-12-15
against a fresh `go build -o qwenban .`; the quoted output is real, and the
`.git/openloop-evidence/...` captures are the screens the steps should match.

Outcome map: steps 1–8 → outcome 1 (play level 1 to solved, undo, re-push);
step 9 → outcome 2 (levels are the real Boxoban puzzles); step 10 → outcome 3
(headless mode); steps 11–12 → outcome 4 (terminal restored, resize redraws).

## What to install or build

Pick one, both from the README:

- Release binary:
  ```sh
  curl -L -o qwenban \
    https://github.com/maestroi/QwenBan/releases/latest/download/qwenban-linux-amd64
  chmod +x qwenban
  ```
- From source (Go 1.27+ — `go version` to check):
  ```sh
  git clone https://github.com/maestroi/QwenBan.git
  cd QwenBan
  go build -o qwenban .
  ```

Run every step below from the directory holding `./qwenban`. If you built it,
rebuild right before these steps (`go build -o qwenban .`) so the binary is
not stale.

## Play the game

1. **Version.** Type `./qwenban --version`.
   You should see exactly:
   ```
   qwenban 0.1.0
   ```
   and the shell prompt back (exit 0).

2. **Level list.** Type `./qwenban`.
   You should see a full-screen list: first line `Levels 1-100`, then rows
   `>   1`, `    2`, `    3` … down to `   30` (the `>` marker on level 1),
   and the last line `Up/Down W/S: move  Enter: open  q/Esc: quit`.
   Match it against `.git/openloop-evidence/m4.txt` (list capture from
   checks/m4.sh) and
   `.git/openloop-evidence/ux/1215-1827-Release-play-a-fresh-tester/01-start.txt`.
   Press Down three times: the marker moves to `>   4`
   (`.git/openloop-evidence/ux/1215-1827-Release-play-a-fresh-tester/02-after-down.txt`
   shows `>   4` after three Downs; the list scrolls as you go down).

3. **Open level 1.** Press Enter (with the marker back on level 1, or
   `./qwenban --level 1` to start there directly).
   You should see the board, then a blank line, then:
   ```
   Level 1/100  moves 0  pushes 0
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```
   The ten board rows are:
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
   Match the whole screen against `.git/openloop-evidence/ghost.txt`
   (13 lines: board, blank, status, legend — no list rows below it).

4. **Move and push (outcome 1: counters match the moves made).**
   - Press Up: the box above `@` is pushed onto free floor — status becomes
     `Level 1/100  moves 1  pushes 1`.
   - Press Down: you walk back down — `moves 2  pushes 1`.
   - Press Down again: nothing happens (bottom wall) — counters stay
     `moves 2  pushes 1`; a blocked move counts no move.
   This is exactly the sequence checks/m5.sh runs (`play: 17 steps passed`,
   `M5 OK`); it was replayed in one 33-step session on 2026-12-15.

5. **Undo and restart.** From that state press u: the last move is undone —
   `moves 1  pushes 1`. Press r: the level resets — `moves 0  pushes 0` and
   the board is back to the start-of-level screen.
   checks/m6.sh does the same with a push: Up (pushes 1), u → `moves 0
   pushes 0` with the screen cmp-identical to the start-of-level capture
   (`.git/openloop-evidence/m6.txt`: `play: 20 steps passed`, `M6 OK`).

6. **Solve level 1.** Type the 23-move solution `wwwwsssdwwwwdsdwawaaasd`
   (w/a/s/d are up/left/down/right in the game — do NOT type the headless
   `uuuu...` string here, because u and r are undo/restart). When the last
   box lands on a goal the status becomes exactly:
   ```
   Solved in 23 moves, 15 pushes. Enter: next level
   ```
   and all four boxes show as `*`. Match against
   `.git/openloop-evidence/ux/1215-1827-Release-play-a-fresh-tester/12-solved.txt`;
   checks/m7.sh asserts the same line (`play: 9 steps passed`, `M7 OK`).

7. **Undo after solved, push again (outcome 1).** Press u: the solved line
   disappears and the status reads `Level 1/100  moves 22  pushes 14` with
   the pushed box back off its goal
   (`.git/openloop-evidence/ux/1215-1827-Release-play-a-fresh-tester/13-after-undo.txt`).
   Press d again (the solution's last move, a push): the solved line comes
   back (`14-solved-again.txt`). Press Enter: a fresh level 2 opens —
   `Level 2/100  moves 0  pushes 0` (`15-level2-after-solved.txt`).
   checks/m6.sh also proves u and r still work after the solved line.

8. **Back to the list.** Press Esc: the list returns with the selection kept
   (`>   1`). This was replayed in the 33-step session on 2026-12-15
   (`play: 33 steps passed`).

## The levels are the real thing (outcome 2)

9. Run `sh checks/m3.sh`. It downloads the pinned Boxoban file
   (`unfiltered/test/000.txt`, commit 78011d8 — see REFERENCES.md) and diffs
   all 100 embedded levels against puzzles 0–99 row for row. You should see
   `M3 OK` and exit 0 (run today: `M3 OK`). It can fail: a deliberately
   corrupted reference gave `level 1 row 3: got "## .   $.#", want
   "## .   $.X"` (CHECKS.md).

## Headless mode (outcome 3)

10. No terminal needed:
    - `./qwenban --headless --level 1 --moves u` prints the board with the
      box pushed up (`#####$$###` / `#####@ ###` rows) and, as its last line,
      `not solved`, exit 0.
    - `./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr`
      (the same solution in l/u/r/d letters) ends with `solved`, exit 0.
    - `./qwenban --headless --level 1 --moves x` prints one line
      `invalid move 'x': want l, u, r or d` and exits 1.
    - `./qwenban --level 0` prints `invalid level "0": want 1-100`, exit 1;
      `./qwenban --bogus` prints `unknown flag: --bogus`, exit 1.
    All of these were run on 2026-12-15 with the output quoted above;
    checks/m1.sh and m2.sh assert the same (`M1 OK`, `M2 OK`).
    Direct start: `./qwenban --level 50` opens level 50 straight
    (`.git/openloop-evidence/ux/1215-1827-Release-play-a-fresh-tester/17-level50-direct.txt`;
    checks/m8.sh uses `--level 42` → `M8 OK`).

## Terminal behaviour (outcome 4)

11. **Resize.** While a level is open, make the terminal window smaller or
    larger: the board and status redraw in place — no full-screen clear, no
    ghost rows. Machine-checked by `sh checks/m8.sh` (tmux 100x40 → 120x50,
    the capture must differ and the board must still be drawn): run today,
    `M8 OK`; see also
    `.git/openloop-evidence/ux/1215-1827-Release-play-a-fresh-tester/18-resize-small.txt`.

12. **Quit — how to end.** Press q (from a level; from the list, q quits too —
    Esc from a level only returns to the list). You should see: exit code 0,
    the shell prompt answering immediately, the cursor visible, and the
    terminal exactly as before the game (no alternate-screen residue). Every
    check's final `ended` step asserts this (m1–m8 all `OK` on 2026-12-15),
    including the 33-step session in step 8.
