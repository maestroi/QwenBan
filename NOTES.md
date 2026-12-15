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
