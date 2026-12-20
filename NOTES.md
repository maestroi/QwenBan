# NOTES

- [solo] (2026-12-20) Built the whole game from an empty repo (docs only).
  Verified, with real output:
  - `go build -o qwenban .` OK; `./verify.sh` → `verify: OK`; `go test ./...`
    → `ok qwenban`, `ok qwenban/levels`, `ok qwenban/sokoban`.
  - `./qwenban --version` → `qwenban 0.1.0` (rc 0). `--level 0` →
    `qwenban: level 0 out of range 1-100` (rc 1); `--level 101`, `--level -3`,
    `--level x`, `--bogus`, `junk` → one-line error, rc 1, no panic.
  - Headless: `--headless --level 1 --moves ""` → the 10 level rows +
    `not solved` (rc 0); `ll` → identical board (walls block); recorded
    solution `UUUUdddrUUUURdrUlULLLdR` → `solved` (rc 0); its lower-case form
    prints the same board; `lu!x` → `qwenban: invalid move letter '!' at
    position 2` (rc 1, one line).
  - M2: fetched the pinned `unfiltered/test/000.txt` and `LICENSE`
    (commit 78011d8); all 100 levels equal puzzles 0-99 row for row (compared
    through the game's own headless output, 10x10, 4 `$`/4 `.` each);
    `levels/LICENSE` diffs clean against the pinned Apache-2.0 LICENSE;
    README names the source. `sh checks/m1.sh`..`m8.sh` → all `OK`.
  - Drove the TUI with `openloop play` (tmux): list shows
    `qwenban - levels 1-100 (Boxoban)` and 1..36; Down Down + Enter →
    `Level 3/100  moves 0  pushes 0`; Esc → list; q → `ended 0` and the
    pre-program screen text is back (alt screen left, shell answers).
  - Level 1 playthrough: `w` → `Level 1/100  moves 1  pushes 1` and row 7
    `#####$$###` (box pushed); `u` → screen byte-identical to the pre-move
    screen; `r` → counters 0, screen identical; WASD solution →
    `Solved in 23 moves, 15 pushes. Enter: next level` with all four `*` on
    the board; `u` after solved → `moves 22  pushes 14`; Enter →
    `Level 2/100` showing puzzle 1's rows; Esc → list with selection on 2.
  - Resize: tmux `resize-window` 80x24→100x40 redraws in place (title back at
    line 1, window grows to 36 items; board view keeps status at line 1);
    15/15 stress runs survived resize and quit with status 0. `go test`
    covers after-level-100 → list, undo/restart after solved, list clamping.
  Could not verify / caveats:
  - Cursor visibility after quit: tmux text capture cannot show the cursor
    glyph. The exit writes `\x1b[?25h\x1b[?1049l` (code) and the product-level
    checks (screen restored, shell answers) pass; a visible-cursor eyeball
    check was not possible with the text-only play backend.
  - The CI and release workflows exist and are checked locally (m8: files,
    triggers, steps; local build prints 0.1.0) but were never run on GitHub
    Actions — no push/tag here; a person tags the merge.
  - `levels.TestMatchesPinned` skips when the network is down at test time;
    the hard row-for-row compare lives in `checks/m2.sh` (run with network).
  - One early tmux run looked like the process died after a resize; a 15-run
    stress plus wrapped runs showed clean behaviour — it was my own shell
    chaining misreading `no server running` after a clean quit.
  - `openloop play` has no resize step, so resize was verified with a manual
    tmux session (`tmux resize-window` + `capture-pane`), not in a check.
- [ux] 1220-0647 First play (blind). `openloop play` tmux on pre-filled screen: list Up/Down/Enter/q/Esc clean
  (old text gone, `ended 0`); solved level 1 via 23 arrow keys -> `Solved in 23 moves, 15 pushes`, Enter -> L2;
  WASD counters matched; u after solved 23/15->22/14, r ->0/0; list scrolled to 41 and played; `--level 100`
  loads; resize 100x40->60x20 redrew; `--version` 0.1.0; bad flags exit 1; headless README example `solved`,
  bad 'x' exit 1, blocked 'l' no-op; pinned upstream 000.txt first 100 puzzles byte-identical to levels data.
  Verdicts: M1-M6 met, M7 met except after-100->list (not played), M8 met locally. Gap: `--help` unknown-flag
  exit 1; later: `--help` naming keys, list position indicator, cursor-after-quit unverifiable in text captures.
