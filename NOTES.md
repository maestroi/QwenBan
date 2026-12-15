# NOTES

- [checks] Wrote checks/m1.sh…m10.sh, one per ACCEPTANCE milestone; each fails today (no Go
  sources / no levels/000.txt) and m1.sh was proven to pass on the bench branch worktree
  (`M1 OK`, 12 openloop-play steps), so "0 exactly when met" holds both ways. Interfaces the
  scripts define as contract: m6 replays file levels via `--headless --file FILE --moves SOL`
  (last line `solved`); m7/m9 drive the TUI with arrow keys, never solution letters (u/r are
  undo/restart in the TUI); m8's big8 level is 20 rows × 10 cols, 8 boxes/8 goals, written by
  the script into testdata/ (gitignored). Dead ends: first m1 draft expected the board on the
  list screen (fixed); m7's first dead-scan checked walls relative to push direction (wrong for
  vertical pushes — rewrote as plain corner check).
- Evidence: `for i in 1..10; do sh checks/m$i.sh; done` → all rc=1 (`go: cannot find main
  module` / `M7/M9 FAIL: levels/000.txt missing`); bench worktree `sh checks/m1.sh` →
  `M1 OK`; item check `sh -c 'ls checks/m1.sh … && ! sh checks/m1.sh'` → rc=0;
  `./verify.sh` → `verify: no Go sources yet` rc=0. m7 ground truths checked by hand:
  dead-scan awk → `22 Right` (level 22 box (6,8)→(6,9), walls at (5,9) and (6,10), not a
  goal); sim awk on the Wiki example + documented `R` → `2 3 right`; one-key-push awk on
  puzzle 0 → `Up`.
- [qa] QA-PASS | - `ls checks/m1.sh … m10.sh` → all 10 exist; `for i in 1..10; sh checks/m$i.sh` → all rc=1 (`M* FAIL: go build`; m7/m9 `levels/000.txt missing`), matching the claim. | - Item check `sh -c 'ls checks/m1.sh … && ! sh checks/m1.sh'` → rc=0; `./verify.sh` → `verify: no Go sources yet`, rc=0 (bootstrap no-op per DIRECTION ruling; m1 correctly demands `verify: OK` post-M1, not this). | - Reproduced the m1-passes-on-bench claim myself: worktree of `openloop/bench-2026-12-15-1500` + this branch's m1.sh → `play: 12 steps passed` / `M1 OK`, rc=0 — "exits 0 exactly when met" holds both ways; worktree removed after. | - Scripts test the product only (grep for PLAN/GOAL/NOTES.md in checks/*.sh: no hits); m4/m5/m6 fetch the exact pinned 78011d8c URLs from REFERENCES.md into testdata/ (gitignored); m6 defines `--headless --file FILE --moves SOL` → last line `solved`; m7/m9 drive the TUI with `key` arrows + h/u/q; m8 writes and validates the 20×10 big8 level. | - Note (not a fail): m7's hand-checked ground truths (`22 Right`, `2 3 right`, `Up`) are only statically reviewable today since levels/000.txt does not exist yet; no game code or timing changed in this increment.
- [M1] Merged v0.1.0 source from `openloop/bench-2026-12-15-1500` (git merge, resolved: kept
  this branch's docs + checks/m1..m10.sh, restored root GOAL.md/REFERENCES.md against the bench
  branch's delete, archived bench's checks/m1..m9.sh under goals/01-*/checks/); `git rm --cached
  qwenban` + `/qwenban` in .gitignore. Evidence: pre-merge `sh checks/m1.sh` → `M1 FAIL: go build`
  (red); post-merge `sh verify.sh` → `verify: OK`, `go test ./...` → `ok qwenban 0.015s`,
  `go build -o qwenban . && ./qwenban --version` → `qwenban 0.1.0` with `git status` clean,
  `sh checks/m1.sh` → `play: 12 steps passed` / `M1 OK`. Dead end: none — the merge conflicts were
  all add/add doc pairs with one obvious owner each.
- [qa] QA-PASS M1 (2026-12-15) | - `sh verify.sh` → `verify: OK` rc=0; `go build -o qwenban . && ./qwenban --version` → `qwenban 0.1.0`, `git status --porcelain` empty, `git ls-files` has no `qwenban` (untracked, `/qwenban` in .gitignore); merge bfa37ee (parent d8db112 = bench tip) and game/tui/main/headless/levels sources identical to openloop/bench-2026-12-15-1500 (empty diff). | - `sh checks/m1.sh` → `play: 12 steps passed` / `M1 OK`; pre-merge red claim consistent: b4f0316 has 0 .go files and the binary tracked; prior goal's checks archived under goals/01-*/checks/. | - Own openloop play run (15 steps, rc=0): list `Levels 1-100` numbered → Enter → board of `#` walls with $/. and legend fills the screen; Up → moves 1, WASD w → moves 2, u → moves 1, r → moves 0, Esc → back to list, q → ended 0; raw `script` capture shows exactly one \e[2J (entry only, no flicker). ACCEPTANCE M1 fully met by real output; M2–M10 not in this milestone. | - Note (not a fail): my first run pressed Down on level 1 where a wall blocks it — moves stayed 0, correct behaviour, my key choice was wrong.
- [M2] Wired `solve FILE`: main dispatch → xsb.go ParseLevels (blank-line levels, trailing padding
  trimmed, box=goal counts) → solver.go A* over (boxes, player) states, corner-deadlock pruning,
  moves lowercase=walk/uppercase=push; game.go NewGame now builds from level text (rectangular, any
  size) per ARCHITECTURE, headless/tui stamp g.Level for built-ins. Evidence: pre-impl `sh
  checks/m2.sh` → `M2 FAIL: solve exit 1 ... unknown flag: solve`; stub red `go test` → 5 fails
  (ok=false / not-implemented); post: `M2 OK`, `verify: OK`, `ok qwenban 0.004s`. Dead ends: first
  replay-test level had 2 goals/1 box (solver right, data wrong); `'*'` duplicate switch case in
  xsb (compile) — fixed. Closed-wall validation left for M3 per plan.
- [qa] QA-PASS M2 (2026-12-15) | - `sh verify.sh` → `verify: OK` rc=0; `go test ./... -count=1` → `ok qwenban 0.016s`; `sh checks/m2.sh` → `M2 OK` rc=0; `solve t.xsb` (Wiki example `##### / #@$.# / #####`) → one line `R`, rc=0 — all as claimed. | - Pre-impl red claim reproduced: worktree at 95806ba → `sh checks/m2.sh` → `M2 FAIL: solve exit 1, want 0: unknown flag: solve`, matching NOTES.md. | - End-to-end beyond the check: solver solves Boxoban puzzle 0 (embedded levels/000.txt) in 0.016s → `UUUUdddrUUUURdrUlULLLdR`; `./qwenban --headless --level 1 --moves <that>` → last line `solved` rc=0; `sh checks/m1.sh` → `play: 12 steps passed` / `M1 OK`; real TUI run via openloop play (list → Enter → board of `#` → Up/Down → Esc → q) → `play: 8 steps passed` rc=0, raw capture shows exactly one \e[2J (no flicker). ACCEPTANCE M1+M2 met by real output; M3–M10 not claimed here. | - Note (not a fail): ragged rows — GOAL.md says "rows may differ in length" — give a false `no solution` rc=1 on solvable levels (e.g. `#@  $.#` width 7 between width-5 wall rows: solver errors on width mismatch, Solve swallows it as unsolvable; solution `rrR` exists). Rectangular and trailing-padded levels solve fine; no M2 claim or check covers ragged rows, but a later input-handling milestone should own it.
