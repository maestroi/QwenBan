# ACCEPTANCE.md — checking the qwenban goal without trusting anyone

## What the goal targets [known: GOAL.md, REFERENCES.md, ls]
- `qwenban` — a Sokoban game in Go, terminal UI over SSH; binary built by `go build -o qwenban .` at repo root; Go 1.27, stdlib (+ golang.org/x/term if needed).
- Input: first 100 puzzles of DeepMind Boxoban `unfiltered/test/000.txt`, pinned commit 78011d8c… of google-deepmind/boxoban-levels, Apache-2.0; not yet vendored — repo is docs-only (no code, no go.mod, no levels/). No ROMs, no reference images exist.
- Level 1 = puzzle 0, fetched this session; a solution verified by simulation here [known]: `urUUUUdrrululllrddrdddlUUUUlurrr` = 32 moves, 17 pushes, every move executes.

## Milestones — ladder; each check passes before any merge
M1: Build, version, clean errors — `go build -o /tmp/q .` succeeds; `--version` prints a version; `--level 101` and an unknown flag each print one line of error and exit 1, never a panic. Check: `go build -o /tmp/q . && /tmp/q --version; /tmp/q --level 101; echo $?` → version line, error line, `1`.
M2: Browse the level list — `./qwenban` shows levels 1–100 with a selected marker; arrows/W-S move it, Enter starts, q/Esc quits restoring the terminal (cursor shown, screen as before) [from memory: plain numbered list on the normal screen]. Check: `openloop play -- ./qwenban < script` (down ×3, q) exits 0 with the screen restored.
M3: Play level one (MVP) — level 1 draws the 10 rows below in standard characters (`#` wall, `@` player, `$` box, `.` goal, space floor) on an alternate screen, status `Level 1/100  moves 0  pushes 0` plus the key-help line [from memory: monospace, no colours, board roughly centred]; arrows/WASD move and push boxes; walls do not move and count nothing. Check: `openloop play -- ./qwenban --level 1 < script` typing the 32-move solution ends with `Solved in 32 moves, 17 pushes. Enter: next level` and a board of all four boxes on goals.
M4: Undo, restart, chaining — `u` undoes the last move (a push with its box), `r` restarts, both work after solving; Enter on the solved line starts the next level, after 100 back to the list [known: GOAL]. Check: `openloop play` script: solve level 1, `u` → `moves 31`, `r` → reset board `moves 0`, solve again, Enter → level 2.
M5: Headless play — `./qwenban --headless --level N --moves S` prints the level's rows then `solved` or `not solved` as last line, exit 0; a non-move letter gives a one-line error, exit 1; blocked moves do nothing. Check: `./qwenban --headless --level 1 --moves urUUUUdrrululllrddrdddlUUUUlurrr` → last line `solved`, exit 0; `--moves X` → exit 1; `--moves d` → unchanged board, `not solved`, exit 0.
M6: All levels match Boxoban — level N is puzzle N-1 of 000.txt row for row [known: GOAL + fetched file]. Check: download 000.txt from the pinned URL; for N in 1..100 the headless board of level N with no moves equals that puzzle's 10 rows (loop comparing output to the file); all 100 match.
M7: Terminal left as found — quitting from list or level leaves the terminal exactly as it was; a resize while playing redraws the board [known: GOAL]. Check: `openloop play` script quitting from a level captures a screen identical to before start; a resize step shows the redrawn board.
M8: CI, release, README — a GitHub Actions workflow runs go build/vet/test, empty `gofmt -l` and headless checks; a `v0.1.0` tag builds linux/amd64 and publishes a Release with the CHANGELOG notes; README covers install, keys, headless, level source, Apache-2.0 LICENSE beside the levels [known: GOAL]. Checks (local only): workflow file exists with those steps; `./qwenban --version` prints `0.1.0` matching the CHANGELOG; README and LICENSE files exist.

## Ground truth outside the code
- Boxoban levels: pinned URL in REFERENCES.md (commit 78011d8c86ad423bfb2e1005012393b4c3c24409), Apache-2.0; fetched this session [known]. Puzzle 0 (= level 1), verbatim [known]:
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
- Sokoban characters, solution letters (`u d l r`, upper case = push) and "solved" per the Sokoban Wiki cited in REFERENCES.md; Boxoban format (10×10, four boxes/goals, `; N` headers, 1000/file) [from memory, restated in GOAL.md].
- Repo gate: `verify.sh` (build/vet/gofmt/test; skips until go.mod exists) [known]; OpenLoop helpers `openloop play`/`look`/`gate` listed in TOOLS.md [known].
- No reference images, no test ROMs, no other inputs — only 000.txt at the pinned commit [known: ls + REFERENCES.md].