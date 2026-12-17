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
- [devops] 2026-12-17 release prep: verified the release plumbing with
  real runs, fixed the docs to match, proved the README in a fresh
  clone. Workflows: `.github/workflows/ci.yml` and `release.yml` both
  parse as YAML (python3 yaml.safe_load); actionlint is not installed
  here, so skipped. Every CI step run locally on this tree:
  `gofmt -l .` empty; `go build ./...`, `go vet ./...` pass;
  `go test ./...` -> `ok qwenban/game`, `ok qwenban/levels`;
  `./verify.sh` -> `verify: OK`; headless outcomes: level 1 solution
  -> `solved`, level 100 -> `solved`, `--moves d` -> `not solved`,
  `--moves x` rejected (all four pass). Release steps simulated with
  v0.1.0: tag matches `var version = "0.1.0"` in main.go;
  `GOOS=linux GOARCH=amd64 go build -ldflags "-X main.version=0.1.0"
  -o qwenban-linux-amd64 .` builds; `--version` -> `qwenban 0.1.0`;
  the awk CHANGELOG extraction yields a non-empty notes.md (24 lines).
  REFERENCES.md: all four links return HTTP 200. TRY-IT.md: every
  quoted output re-run and matched (level 3 and level 1 start boards,
  level 1 solved board + `Solved in 23 moves, 15 pushes` per
  21-level1-solved.png, the three error lines); added the two success
  outcomes it missed: level data (`sh checks/m2.sh` real output:
  `m2: OK` after the three match lines) and resize redraw (ran it
  myself in a private tmux server: level 1 at 100x40, `tmux
  resize-window` to 60x24 -> board + `Level 1/100  moves 0  pushes 0`
  redraw in place; `q` -> exit 0, shell answered `restored-42`);
  restructured so the guide ends with how to quit. ARCHITECTURE.md:
  fixed the stale `State.Restart()` line (restart is `st =
  game.NewState(lv)` in tui.go). README: noted u/r keep working after
  solving. Fresh-clone proof of the README (commit eaef834), exactly:
  `git clone . $(mktemp -d)` -> `Cloning into '/tmp/tmp.5KfxajxfQy'...
  done.`; then `go build -o qwenban .` (clean), `./qwenban --version`
  -> `qwenban 0.1.0`, `./qwenban --headless --level 1 --moves
  'UUUUdddrUUUURdrUlULLLdR' | tail -1` -> `solved`, `./qwenban
  --level 101` -> `qwenban: level 101 out of range 1-100`, exit 1.
  No v* tags exist yet (`git tag -l 'v*'` empty), so CHANGELOG 0.1.0
  stands; suggested tag for the person: **v0.1.0** (pushing the tag is
  a person's action; the release workflow then builds and publishes
  `qwenban-linux-amd64` with the 0.1.0 CHANGELOG section as notes).
- [openloop] 2026-12-17 restored the verified goal-1 tree: `git fetch origin refs/pull/16/head && git merge FETCH_HEAD` (30426a2), conflicts per recorded rules — this run's PLAN/DIRECTION/ACCEPTANCE/ARCHITECTURE/TOOLS kept, 30426a2's NOTES/CHECKS + all code taken as-is, verify.sh via `git checkout --ours` (`git diff 9021432 -- verify.sh | wc -l` = 0, byte-identical, never edited).
- Lesson: this run's bootstrap .gitignore (9a2ea03) lacked the `/qwenban` entry, so "keep ignoring the built binary" needed that line re-added (m8 asserts `git check-ignore -q qwenban`); the previous attempt died only because it edited verify.sh.
- Evidence: `./verify.sh` -> "verify: OK" (go build/vet/test/gofmt on merged code); `sh checks/m8.sh` -> "m8: OK".
- [qa] ./verify.sh -> "verify: OK" rc=0; sh checks/m1..m8.sh -> all "mN: OK"; git diff 30426a2 HEAD (code) empty; verify.sh byte-identical to 9021432; .gitignore keeps /qwenban — merge rules held. | CLI: --version -> "qwenban 0.1.0"; --level 0/101/--bogus -> one-line error rc=1; --headless --level 1 --moves U -> puzzle-0 frame with box pushed, "not solved" rc=0; full solution -> "solved". | TUI via openloop play (rc=0, 18 steps): list selection moves, Enter -> "Level 1/100", arrows solve -> "Solved in 23 moves, 15 pushes. Enter: next level" (matches TRY-IT), u -> moves 22, r -> moves 0, Enter -> "Level 2/100", Esc -> list, q -> exit 0, shell answers; raw capture has exactly one \e[2J (no flicker); tmux resize 100x40->60x24 mid-level redraws full board. | ACCEPTANCE M1-M7 all met by real runs above (M2 via m2.sh pinned-URL diff). Note: openloop look refuses ASCII Sokoban screens (needs image/block capture), so screen correctness was judged by row-for-row text compare against ACCEPTANCE.md's puzzle-0 frame — exact match, initial and post-push frames.
