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
