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
- [solo] 2026-12-17 02:20 verification pass (qwenban v0.1.0): re-ran
  everything against the committed tree. `./verify.sh` -> `verify: OK`;
  `go test ./...` -> `ok qwenban/game`, `ok qwenban/levels`;
  `sh checks/m1.sh`..`m8.sh` all end `OK` (m1: `--version` ->
  `qwenban 0.1.0`, `--level 101/0/abc`, `--bogus` one line + exit 1;
  m2: levels file == pinned 000.txt puzzles 0-99 fetched from the
  REFERENCES URL, level 1/100 headless draws match; m3: headless
  empty/solution/blocked/bad-letter all as GOAL says; m4-m7: openloop
  play green, 15+4/15/19/7+3+8 steps; m8: workflows, README, licence,
  no committed binary). Drove the game by hand with openloop play:
  list -> Enter -> level 1 -> 23 solution arrows -> `Solved in 23
  moves, 15 pushes. Enter: next level` -> `u` -> `moves 22 pushes 14`
  with the box back off its goal -> Right -> solved again -> Enter ->
  level 2 -> Esc -> list -> q -> shell answers (18 steps passed); u/r
  at 0 moves and Esc from a level also fine (13 steps). Headless by
  hand: `--moves ''` -> puzzle 0 rows + `not solved`; upper- and
  lower-case solutions of levels 1 and 100 -> `solved`; `d` blocked ->
  unchanged; `x` -> `qwenban: bad move letter "x"` exit 1; missing
  `--level`/`--moves` under `--headless` and `--moves` without
  `--headless` -> one line, exit 1. Could not verify: a real GitHub
  Actions run and a published release (pushing a tag is a person's
  action; only the workflow files and the local 0.1.0 version are
  checked), and anything beyond a local tmux-driven terminal (SSH
  specifics). Note: a second builder session ran in this repo
  concurrently (commit e843286); its docs and mine agree in substance,
  the tree keeps the verified versions.
