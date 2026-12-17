# NOTES

- [solo] 2026-12-17 goal 1 (qwenban v0.1.0): built the whole game from
  the docs-only reset — `game/` (pure Sokoban rules: parse, move/push
  with blocked moves counting nothing, undo with the box, solved,
  rows), `levels/` (puzzles 0–99 of Boxoban `unfiltered/test/000.txt`
  at commit 78011d8 embedded, 1200 lines, Apache-2.0 LICENSE beside
  them), `tui/` (list 1–100 + board, raw mode/alt screen via x/term,
  SIGWINCH redraw, terminal restored exactly), `main.go` (`--level N`,
  `--version`, `--headless --level N --moves`, one-line errors exit 1),
  tests, CI + release workflows, README/CHANGELOG/TRY-IT/CHECKS,
  checks m1–m8 per ACCEPTANCE.md, all passing; `./verify.sh` OK.
  Known-good solutions verified headless and by key: level 1
  `UUUUdddrUUUURdrUlULLLdR` (23 moves, 15 pushes), level 100
  `rurrDrdLdDuuLUlDDlDldR` (22 moves, 9 pushes). The harness reset the
  repo twice mid-build (fresh clones, new branches); everything was
  rebuilt from context and committed. Gotchas: `$?` after an `if` is
  the if's status, not the command's (check scripts capture rc via
  `|| rc=$?`); tmux `capture-pane -p` strips SGR attrs; level 1's only
  free start direction is Up (a push).