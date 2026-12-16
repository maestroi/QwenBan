# Notes

- [solo] Built the whole goal (GOAL.md) on the green field and verified each
  ACCEPTANCE.md milestone from the product as a person sees it. Toolchain
  go1.27.0 linux/amd64; `./verify.sh` → `verify: OK` (build, vet, test, gofmt).

  Verified (command → real output):
  - M1 `./qwenban --version` → `qwenban 0.1.0`; `--level 0` →
    `qwenban: level 0 out of range (want 1-100)` rc 1; `--level 101` likewise;
    `--level abc` → `qwenban: --level wants a number, got "abc"` rc 1;
    `--bogus` → `qwenban: unknown flag "--bogus"` rc 1; `--level` (no value),
    `--moves x`, `--headless` alone each one line + rc 1; no panics (`sh checks/m1.sh` → `m1: OK`).
  - M2 `go test -run TestLevelsMatchUpstream` (fetches the pinned 000.txt,
    diffs all 100 embedded levels row for row) → PASS (`sh checks/m2.sh` → `m2: OK`).
  - M3 `--headless --level 1 --moves u` → board with rows 7-9 `#####$$###`,
    `#####@ ###`, `##### ####`, last line `not solved`, rc 0; `--moves U` same
    board; `--moves d` (into the wall) unchanged board; `--moves lxl` →
    `qwenban: bad move "x": want l u r d (any case)` rc 1; puzzle 0's derived
    winning sequence `uuuudddruuuurdrulullldr` (23 moves, 15 pushes, from a BFS
    solver) → last line `solved`, rc 0 (`sh checks/m3.sh` → `m3: OK`).
  - M4 `openloop play` on `./qwenban`: list shows levels 1-100 (`qwenban -
    Sokoban: levels 1-100` … `100`), Down+Enter → `Level 11/100  moves 0  pushes 0`
    + hint line `arrows/WASD move  u undo  r restart  Esc list  q quit`; Left
    pushes → `moves 1  pushes 1`; Down (wall) counts nothing; Esc → list; q →
    `ended 0`; `s`+Enter on the list also reaches level 11; `w` there →
    `moves 1  pushes 1`; `--level 5` starts level 5 directly, `w` →
    `moves 1  pushes 0` (`sh checks/m4.sh` → `m4: OK`).
  - M5 level 1 played to solved with 23 arrow-key presses →
    `Solved in 23 moves, 15 pushes. Enter: next level`; `u` →
    `Level 1/100  moves 22  pushes 14` (push undone with its box); Right →
    solved line again; `r` → `moves 0  pushes 0`; Enter after solving →
    `Level 2/100  moves 0  pushes 0`; on level 100, puzzle 99's derived
    solution (22 moves, 9 pushes) then Enter → back to the level list
    (`sh checks/m5.sh` → `m5: OK`).
  - M6 tmux-driven: after `q` from the list and Esc+`q` from a level, the
    prior shell screen is intact (top lines identical, `M6-PREFILL` still
    there), no game frame left, shell answers; resizing the window 80x24 →
    80x13 while playing redraws the board re-anchored (row 2 = first board
    row `##########`, status line on row 13 — not tmux reflow); `openloop
    play` `ended 0` after quitting both from the list and from a level
    (`sh checks/m6.sh` → `m6: OK`).
  - M7 `.github/workflows/ci.yml` runs go build, go vet ./..., go test ./...,
    `test -z "$(gofmt -l .)"` and the headless outcomes (levels 1, 5, 100 +
    the solved sequence) on push/PR; v* tags build linux amd64, check
    `--version` matches the tag, and publish via softprops/action-gh-release
    with the CHANGELOG section (awk-extracted, tested locally) as notes.
    README covers install, keys, headless mode, level source + licence;
    LICENSE.txt (Apache-2.0) ships next to levels.txt; `/qwenban` in
    .gitignore and `git ls-files` shows no binary (`sh checks/m7.sh` → `m7: OK`).
  - Docs: README.md, CHANGELOG.md (0.1.0 section), TRY-IT.md (numbered steps
    with the real outputs above), CHECKS.md lists `sh checks/mN.sh` for m1-m7.

  Could not / did not:
  - Never pushed a tag or published a release (forbidden for me): the release
    path is proven locally only — workflow exists, local `go build` +
    `--version` prints the tag's version 0.1.0, awk note-extraction tested.
  - GitHub Actions itself never ran here (no push); the workflow is verified
    by content (m7) and its commands run locally.
  - tmux offers no cursor-visibility query; "cursor shown" is asserted via the
    explicit `\x1b[?25h` in restore plus screen content and shell answers.
  - `openloop play` has no resize step, so m6's resize uses tmux
    `resize-window` directly (private server, killed on exit).
  - Note: `openloop play`'s `expect` races the first draw; all checks use
    `wait` (poll) instead.

- [ux] First play, fresh/blind via `openloop play` (real tmux) + raw pty recordings; evidence `.git/openloop-evidence/ux/1216-1802-First-play-a-fresh-tester/` (01-start..20-solved-restart).
  - M1 met: `--version`→"qwenban 0.1.0" exit 0; `--level 0`, `--level 101`, `--bogus`, `--help` each → one-line error exit 1, no panic (README names keys instead of --help; graceful).
  - M4/M5 met: list grid 1-100, Down/s→11, w→1, Enter starts (s+Enter→Level 11/100, w+Enter→Level 1/100); level 1 played from the list with a derived 52-key arrow run: counters matched every screen (4/4 after 4 pushes, 13/8, 42/14), solved line exact `Solved in 52 moves, 17 pushes. Enter: next level`, Enter→Level 2/100; mid-level u→3/3 box restored, r→0/0; after solved u→51/16, r→0/0 (both keep working); WASD d/w/a/s move/push, wall moves count nothing; Esc→list, q→exit; `--level 100` renders directly.
  - M6 met except resize: raw pty shows alt-screen enter+exit and cursor hide+restore on quit, 0 `\e[2J` clears in list and level (in-place redraw via `\e[1H\e[2K`, no flicker), old screen text gone; selection highlight is reverse-video (live-visible, stripped by text capture); resize redraw cannot tell (play has no resize step).
  - M3 met behaviorally: my solution headless → board + `solved` exit 0; `--moves z`→error exit 1; `d` blocked→unchanged; `u` pushes (7,5)→(6,5), player→(7,5). Disagreement: ACCEPTANCE M3's literal rows "#####$###/#####@###" describe an unchanged board vs the real push — notes wrong, game right.
  - M2 met as far as play shows: level 1 matches puzzle 0 ground truth (`#####@####` row, 4 boxes/4 goals); levels 2, 100 render plausible 4/4 boards (full 100-row check is m2's go test). M7 not play-tested beyond --version/README content.
  - Gaps ranked (minor, none blocks first play): 1) `--help` is an "unknown flag" (M1-consistent, README covers keys); 2) selection highlight invisible in plain-text tooling; 3) after-100→list and resize redraw untested from play. No fix items: PLAN.md has no `- [x]` items, no PLAN-archive.md; no `later:` needed — nothing promised by a later item is missing.
