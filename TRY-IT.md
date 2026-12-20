# TRY-IT

Check this goal yourself, as a person. Terminal 100x40 unless noted. Screens
quoted from the blind first play live under
`.git/openloop-evidence/ux/1220-0647-First-play-a-fresh-tester/` (written
here `E/`); real command output lives in NOTES.md (`[solo] 2026-12-20`,
`[ux] 1220-0647`, `[devops] 1220-0650`).

## What to install

Build from source with Go 1.27 or newer:

```sh
go build -o qwenban .
```

No output; `./qwenban` exists. (Once `v0.1.0` is tagged, the Releases page
also carries `qwenban-linux-amd64.tar.gz` — download, `tar xzf`, run
`./qwenban`.)

## Steps

1. Version:

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.1.0
   ```

   Exit code 0 (NOTES `[solo]`).

2. Guard rails — one-line errors, exit 1, never a panic (NOTES `[solo]`,
   re-run `[devops]`):

   ```sh
   ./qwenban --level 0; echo $?
   ```

   ```
   qwenban: level 0 out of range 1-100
   1
   ```

   and `./qwenban --bogus; echo $?` prints `qwenban: unknown flag --bogus`
   then `1`.

3. Headless, untouched board of level 1 (Success looks like #3) — the 10
   level rows with the standard characters, then `not solved`, exit 0
   (`checks/m3.sh`, NOTES `[solo]`):

   ```sh
   ./qwenban --headless --level 1 --moves ""
   ```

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
   not solved
   ```

4. Headless with the recorded solution — the last line flips to `solved`,
   exit 0 (NOTES `[solo]`, `checks/m3.sh`):

   ```sh
   ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -1
   ```

   ```
   solved
   ```

5. A blocked move does nothing, as in the game (NOTES `[solo]`, `[ux]`):

   ```sh
   ./qwenban --headless --level 1 --moves ll | head -3
   ```

   The board is identical to step 3 (walls left and right of the player).
   A letter that is no move fails instead (NOTES `[devops]`):

   ```sh
   ./qwenban --headless --level 1 --moves lu!x; echo $?
   ```

   ```
   qwenban: invalid move letter '!' at position 2
   1
   ```

6. Every built-in level is the Boxoban level it claims (Success looks like
   #2; needs network):

   ```sh
   sh checks/m2.sh
   ```

   ```
   m2: OK (100 levels match the pinned file, LICENSE shipped, README names the source)
   ```

   Each of the 100 levels is diffed row for row against puzzle N-1 of the
   pinned `unfiltered/test/000.txt` (NOTES `[solo]`, re-run `[devops]`).

7. Start the game — the level list (matches `E/01-start.txt`):

   ```sh
   ./qwenban
   ```

   ```
   qwenban - levels 1-100 (Boxoban)

   >   1
       2
       ...
      36

   up/down or W/S select  Enter play  q or Esc quit
   ```

8. Press Down: the selection moves to 2 (matches `E/02-list-moved.txt`);
   press Up: back to 1. Press Enter: level 1's board (matches
   `E/03-level1.txt` / `E/11-level1-fresh.txt`):

   ```
   Level 1/100  moves 0  pushes 0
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
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

9. Press the Up arrow once: the box above the player is pushed one square
   up, the counters tick (matches `E/04-up-blocked.txt`):

   ```
   Level 1/100  moves 1  pushes 1
   ```

   Row 7 of the board now reads `#####$$###`. Left and Right are walls now:
   the counters stay `moves 1  pushes 1` (matches `E/06-left.txt`,
   `E/07-right.txt`).

10. Press `u`: the push is undone with the box, counters back to
    `moves 0  pushes 0`, screen exactly as in step 8 (matches
    `E/08-undo.txt`; `checks/m6.sh` diffs the screens byte-identical).
    Press `r`: the level restarts at `moves 0  pushes 0` (matches
    `E/09-restart.txt`).

11. Play the level out with the arrow keys — Success looks like #1 (23
    moves, 15 pushes; replayed by `[devops]`, 24 steps passed):

    `Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left
    Up Left Left Left Down Right`

    The status line becomes (screen matches `E/12-solved.png`, the solved
    board with all four goals `*`):

    ```
    Solved in 23 moves, 15 pushes. Enter: next level
    ```

12. Press `u` once after solving: the counters go back to `moves 22  pushes
    14` and the level is unsolved again (matches `E/21-undo-after-solved.txt`);
    press Right again and the `Solved in 23 moves, 15 pushes` line returns
    (`[devops]` run) — undo and re-push, counters match the moves made.
    Press `r`: fresh board at `moves 0  pushes 0` (matches
    `E/22-restart-after-solved.txt`) — both keep working after solved.

13. Solve again (step 11's keys) and press Enter: level 2 loads with
    puzzle 1's rows (matches `E/13-level2.txt`):

    ```
    Level 2/100  moves 0  pushes 0
    ##########
    ###.#   .#
    # $ .. $ #
    #@$    $##
    ######  ##
    ##########
    ##########
    ##########
    ##########
    ##########
    arrows/WASD move  u undo  r restart  Esc list  q quit
    ```

14. Press Esc: back to the level list with the selection on the level you
    just played — 2 here (NOTES `[solo]`; `[devops]` confirmed the same on
    level 1). Press Enter on any level to replay it; `./qwenban --level 42`
    also starts level 42 directly, and `--level 100` loads the last puzzle
    (matches `E/20-level100.txt`, `[ux]` run).

15. Resize while playing — Success looks like #4: drag the terminal window
    (or `tmux resize-window -t <session> -x 60 -y 20` for a tmux pane,
    `[devops]` run). The board redraws in place, status line stays at line
    1, no scrolling (`[solo]` stress: 15/15 runs survived resize and quit
    with status 0; `[ux]` 100x40→60x20 redrew).

## How to quit

16. Press `q` (from a level or the list; Esc first gets you to the list):
    the game ends and the terminal is exactly as it was before — cursor
    shown, screen restored, shell answers (every play run above ends
    `ended 0` with the pre-program screen text back, NOTES `[ux]`; the
    cursor glyph itself cannot be shown in text captures, NOTES `[solo]`).