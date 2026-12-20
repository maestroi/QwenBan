# TRY-IT

Check this goal yourself, as a person. Terminal 100x40 unless noted. Every
step below was run for real; the quoted output is what it printed (NOTES.md,
`[solo]` block for 2026-12-20, and the checks named in each step).

## What to install

Build from source with Go 1.27 or newer:

```sh
go build -o qwenban .
```

No output; `./qwenban` exists. (Once `v0.2.0` is tagged, the Releases page
also carries `qwenban-linux-amd64.tar.gz` — download, `tar xzf`, run
`./qwenban`.)

## Steps

1. Version (checks/g2m8.sh):

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.2.0
   ```

2. The solver on the Sokoban Wiki's example level (checks/g2m2.sh):

   ```sh
   printf '#####\n#@$.#\n#####\n' > /tmp/opencode/t.xsb
   ./qwenban solve /tmp/opencode/t.xsb; echo $?
   ```

   ```
   R
   0
   ```

   One line of `l u r d` letters, upper case for the push; exit 0. The
   solution replays to solved:

   ```sh
   ./qwenban --headless --file /tmp/opencode/t.xsb --level 1 --moves R | tail -1
   ```

   ```
   solved
   ```

3. A hard Boxoban puzzle, in seconds (checks/g2m4.sh fetches both sets from
   REFERENCES.md, splits the first ten of each into own .xsb files, solves
   and replays all twenty):

   ```sh
   curl -sfL -o /tmp/opencode/hard000.txt https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/hard/000.txt
   awk '/^; 0$/{f=1;next} f&&NF{print} f&&!NF{exit}' /tmp/opencode/hard000.txt > /tmp/opencode/h0.xsb
   ./qwenban solve /tmp/opencode/h0.xsb
   ./qwenban --headless --file /tmp/opencode/h0.xsb --level 1 --moves "$(./qwenban solve /tmp/opencode/h0.xsb)" | tail -1
   ```

   ```
   UdLLrruULrddlluUruuruulDrdDuulDrdDllddrrUUUUlDrdddlluuRuuuurDD
   solved
   ```

   (the hard set's first puzzle took 4 ms here; all 999 hard puzzles solve
   in 16.6 s total, worst 440 ms — NOTES.md.)

4. Stuck and bad files give one-line errors, exit 1, never a panic
   (checks/g2m3.sh):

   ```sh
   printf '#####\n#$  #\n#  @#\n#  .#\n#####\n' > /tmp/opencode/dead.xsb
   ./qwenban solve /tmp/opencode/dead.xsb; echo $?
   : > /tmp/opencode/empty.xsb
   ./qwenban solve /tmp/opencode/empty.xsb; echo $?
   printf '#####\n#@$.  #\n#####\n' > /tmp/opencode/open.xsb
   ./qwenban solve /tmp/opencode/open.xsb; echo $?
   ```

   ```
   no solution
   1
   qwenban: /tmp/opencode/empty.xsb: no levels
   1
   qwenban: /tmp/opencode/open.xsb: level 1: not closed by walls
   1
   ```

5. The hint key (checks/g2m5.sh drives this with `openloop play`; by hand:
   start `./qwenban`, Enter on level 1, press `h`):

   ```
   hint: push the box at row 8, column 6 up
   ```

   with the board's row 8 reading `#####H ###` — the box to push next,
   marked. Press the push (`w`): the hint drops (`Level 1/100  moves 1  pushes
   1`). Press `h` again: a new hint from the new position. In a position that
   cannot be solved any more (`./qwenban play /tmp/opencode/dead.xsb`, Enter,
   `h`):

   ```
   no solution from here: u undo, r restart
   ```

6. Playing your own level files (checks/g2m6.sh): `./qwenban play
   /tmp/opencode/t.xsb` opens the list titled `qwenban - t.xsb  levels 1-1`;
   Enter plays it; the push ends `Solved in 1 moves, 1 pushes` with the board
   row `# @*#` (the box as `*`). A 20x10 eight-box file and a Boxoban `; N`
   file (first two puzzles of unfiltered/test/000.txt) play the same way, the
   fetched one rendering 10x10 boards.

7. Progress survives a restart (checks/g2m7.sh; by hand, with a scratch data
   directory so your real progress is untouched):

   ```sh
   XDG_DATA_HOME=/tmp/opencode/data ./qwenban
   ```

   Enter on level 1, solve it (23 moves: `w w w w s s s d w w w w d s d w a w
   a a a s d`), `q`; start `XDG_DATA_HOME=/tmp/opencode/data ./qwenban`
   again:

   ```
   ✓ best 23 moves
   ```

   The file lives in `/tmp/opencode/data/qwenban/`; `rm -rf /tmp/opencode/data`
   and the marks are gone. Progress is per level file: solving the t.xsb
   level marks only that file's list.

8. The old game is unharmed (checks/g2m1.sh): `./verify.sh` prints
   `verify: OK`; the built-in list, board, status line, push, undo and
   headless mode behave as in 0.1.0 (`./verify.sh`, the m1-m8 checks and the
   g2m1 play run above).

To quit: `q` (or Esc from the list) — the terminal is left as it was.