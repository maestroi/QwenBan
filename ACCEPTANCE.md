# ACCEPTANCE — qwenban 0.2.0 (solver, hints, level files, progress)

Target: `qwenban`, a Go terminal Sokoban game (this repo). Inputs it names: `.xsb`/`.sok`/`.txt` level
files in the Sokoban Wiki format; Boxoban `unfiltered/test/000.txt` and `hard/000.txt` (10x10, 4 boxes
each, `; N` headers) from google-deepmind/boxoban-levels at commit 78011d8c (URLs pinned in
REFERENCES.md); the Wiki example level `##### / #@$.# / #####`; a 20x10 eight-box test level to be made.
No `roms/` or `levels/` directory exists here [known: ls]. Game source is NOT on this branch — it lives
on `openloop/bench-2026-12-15-1500` (open PR #1) [known: TOOLS.md, not run].

Ladder (each adds one runnable/visible thing; none needs the whole product):
M1: v0.1.0 game on this branch, unchanged: `go build -o qwenban . && sh verify.sh` prints `verify: OK`;
`./qwenban --version` prints `qwenban 0.1.0` [known: ran]; TUI lists numbered built-in levels, board of
`#` walls, arrows/WASD move, `u` undo, `r` restart, Esc/q quit [from memory: never seen a frame here].
M2: `qwenban solve` on the Wiki example: `printf '#####\n#@$.# \n#####\n' > t.xsb; ./qwenban solve t.xsb`
prints one line `R` (push right), exit 0 [known: format from GOAL.md; solution derived] .
M3: bad input never panics: empty file, level not closed by walls, and box count != goal count each give
a one-line error naming file and level, exit 1 [known: GOAL.md].
M4: first ten puzzles of `unfiltered/test/000.txt` (one `.xsb` each) solved in seconds each [known: file
fetched via curl, `; 0` header, 10x10 grid].
M5: first ten of `hard/000.txt` solved in seconds, not minutes [known: fetched; speed claim from GOAL.md].
M6: every printed solution replays to `solved`: `./qwenban --headless --level N --moves <sol>` last line
`solved`, or replayed on the level in the TUI [known: flag per TOOLS.md].
M7: `h` in play marks the next box to push and status line reads `hint: push the box at row 4, column 6
left` (row/col from 1); after a wrong push the hint still leads if solvable; dead position shows
`no solution from here: u undo, r restart` [known: exact strings from GOAL.md].
M8: `qwenban play file.xsb` opens a level list titled by the file, numbered from 1, playable like the
built-ins; Boxoban `; N` files work the same; a 20x10 eight-box level plays [known: GOAL.md].
M9: progress persists: solved levels marked `✓` with `best 63 moves`, still there after quitting and
restarting; stored per level file under `${XDG_DATA_HOME:-~/.local/share}/qwenban/` [known: GOAL.md].
M10: done: README documents solver/hints/own files/progress; CI runs solver on a few puzzles per set;
VERSION/CHANGELOG say 0.2.0; a `v0.2.0` GitHub Release exists with the CHANGELOG notes (tag pushed by a
person, not by this loop) [known: GOAL.md; release state checkable via `gh release view v0.2.0`].

Ground truth outside the code: (a) pinned Boxoban URLs in REFERENCES.md — verified reachable and format
via curl [known]; expected: solvable 10x10 puzzles, so any correct solution replaying to solved is proof.
(b) Wiki example level above, hand-checkable. (c) `qwenban` binary committed at repo root, runs [known].
(d) Prior game's checks `checks/m1.sh`…`m9.sh` and its ACCEPTANCE.md archived in `goals/01-*/` [known:
listed; contents not re-run]. (e) Progress files in the data dir are the observable record for M9.
Tags: [known] = verified in this repo by command/file; [from memory] = general knowledge; [unsure] =
none needed; no reference images exist, so screen claims are text-only and tagged from memory.
