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
- [ux] 2026-12-17 first play (fresh tester, blind; evidence .git/openloop-evidence/ux/1217-0218-First-play-a-fresh-tester/):
  built per README `go build -o qwenban .`; `--version` -> `qwenban 0.1.0`; `--help`, `--level 101`, headless bad letter `x` -> one-line error, exit 1 (M1 met; GOAL does not promise --help).
  openloop play 100x40: list Down/Enter -> level 2; Right pushed a box (`moves 1  pushes 1`), Down into a wall counted nothing; u/r restored board+counters (M5, M6 met); 44 WASD keys -> `Solved in 44 moves, 16 pushes. Enter: next level`, Enter -> level 3 (M7 met); level 1: 23 keys -> `Solved in 23 moves, 15 pushes` — my independent simulation and the solved screenshot agree row for row; u after solve -> `moves 43 pushes 15`, r -> `moves 0` (M6 met); list scrolls (20x s -> selection 21, Enter -> `Level 21/100`), Esc/q left the old screen back, shell answered (M4 met); raw `script` recording: exactly one `\e[2J` (entry) + alt screen, 42 in-place line redraws, no flicker (M5 met); headless `--level 1 --moves <solution>` -> `solved`, exit 0 (M3 met); pinned-file diff: puzzle 0/1 == levels 1/2 row for row (M2 met by spot-check).
  Cannot tell: resize redraw, level 100 -> back to list, real CI/release run. Ranked gaps (none break GOAL.md, no fix items): later: `--help` flag (today: unknown-flag error); list header shows only `q quit`, omits Esc; board sits top-left with dead space below on a large terminal.
- [solo] 2026-12-17 02:30 independent verification pass (session that
  watched the harness reset the repo twice; verified the committed tree
  as a person would): `./verify.sh` -> `verify: OK`; `sh checks/m1.sh`
  through `m8.sh` each exited 0 ending `OK` (m1 version+errors one line
  exit 1; m2 levels file == pinned 000.txt puzzles 0-99; m3 headless
  empty/solution/blocked/bad-letter; m4-m7 openloop play green; m8
  workflows, README, licence, no committed binary). Drove the TUI by
  hand (21 steps passed): list `>  1`..`  100`, Down/w move selection,
  Enter -> level 1, 23 arrow keys -> `Solved in 23 moves, 15 pushes.
  Enter: next level`, `u` -> `Level 1/100  moves 22  pushes 14` with the
  box back off its goal (`##  @$.  #`), Right -> solved again, Esc ->
  list, q -> shell answers (terminal restored). Headless by hand:
  level 100 `rurrDrdLdDuuLUlDDlDldR` -> `solved`; `--moves ''` ->
  `not solved`; `--moves x` -> `qwenban: bad move letter "x"` exit 1;
  `--level 0` -> `qwenban: level 0 out of range 1-100` exit 1;
  `--version` -> `qwenban 0.1.0`. Resize 100x40 -> 60x20 on level 7:
  board and `Level 7/100  moves 0  pushes 0` redrawn in place, rows
  equal the headless draw. Level 3 board matches TRY-IT.md step 3.
  `git ls-files` has no binary; `qwenban` is git-ignored. Could not
  verify: a real GitHub Actions run and a published release (pushing a
  tag is a person's action; only the workflow files and local 0.1.0 are
  checkable), and SSH-specific behaviour beyond a local tmux terminal.
