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
- [solo] 2026-12-17 goal 0.2.0 — solver, hint key, own level files, progress, release prep. Implemented and proven in this session; commits 1e7701e (code), 6d3b46d (checks + CI), 438022b (docs), plus this record.
  - Baseline before changes: `./verify.sh` -> `verify: OK`; `sh checks/m1.sh`..`m8.sh` -> all `mN: OK`.
  - Hard set fetched from the pinned REFERENCES.md URL (commit 78011d8): `curl -sSfL .../hard/000.txt` -> `/tmp/opencode/boxoban-pin/hard000.txt` (12000 lines, 1000 puzzles); first ten of each set extracted to `testdata/unfiltered-p0..9.xsb` and `testdata/hard-p0..9.xsb` (`; N` header + 10 rows, 11 lines each).
  - Solver (own A* over push-states + Hungarian matching heuristic + dead-square/freeze pruning) first failed every real puzzle (`no solution` for puzzle 0): the freeze test ran on the pre-push box set, so the pushed box's own old cell "blocked" it. Fixed to the post-push set: `go test ./solver/ -count=1 -v` -> all PASS (puzzle 0 solved in 388.908µs); `QB_BENCH=1 go test ./solver/ -count=1 -run TestHardSetTimed -v` -> hard-p0..9 in 1.6/3.0/8.1/3.8/0.9/68.7/8.2/2.4/8.2/18.1 ms, all PASS.
  - CLI real runs: `./qwenban --version` -> `qwenban 0.2.0`; `./qwenban solve wiki.xsb` -> `R` (real 0.002s); `./qwenban solve testdata/hard-p0.xsb` -> `UUddLLrruuLrddlluUruurDuuulDDrdDllddrrUUUUlDrdddlluuRuuuurDD`; `time ./qwenban solve testdata/hard-p5.xsb` -> `real 0m0.062s`; `./qwenban --headless --file testdata/unfiltered-p0.xsb --level 1 --moves "$(./qwenban solve testdata/unfiltered-p0.xsb)" | tail -1` -> `solved`; `./qwenban solve dead.xsb` -> `no solution` rc=1; `./qwenban solve empty.xsb` -> `qwenban: /tmp/opencode/qb2/empty.xsb: no levels` rc=1; `./qwenban play openclose.xsb` -> `qwenban: /tmp/opencode/qb2/openclose.xsb: level 1: not closed by walls` rc=1.
  - TUI via openloop play: wiki `h` -> `hint: push the box at row 2, column 3 right` + board `#@H.#` (12 steps); wrongpush after own moves and a wrong push (undone) -> `row 3, column 3 up` / `row 3, column 4 up`, board `# @H  #` (15 steps); dead -> `no solution from here: u undo, r restart` (6 steps); built-in level 1 `h` -> `hint: push the box at row 8, column 6 up` + `#####H ###` (6 steps); wiki solve+quit+relaunch -> `>   1  ✓  best 1 moves` under a private XDG_DATA_HOME (7+4 steps); built-in level 1 solved with the 23 arrow keys, relaunch under a private HOME with XDG_DATA_HOME unset -> `>   1  ✓  best 23 moves`, default path holds `boxoban000.json` (7+4 steps).
  - Checks: `sh checks/g2m1.sh` -> OK (build, --version, headless puzzle 0 rows + `not solved`, four bad-arg one-liners, m1–m8 all pass); `g2m2` -> OK (32-char solution with pushes, replay solved, dead `no solution` rc=1); `g2m3` -> OK (fixtures diff row-for-row against the pinned hard set; all ten solved and replayed in 0.1s total); `g2m4` -> OK (8+6+16+7 steps); `g2m5` -> OK (9+8+10 steps); `g2m6` -> OK; `g2m7` -> OK (six one-line errors from solve+play, no panic/goroutine); `g2m8` -> OK.
  - Gate: `go test ./... -count=1` -> game/levels/progress/sokfile/solver all ok; `./verify.sh` -> `verify: OK`; `gofmt -l .` -> empty; ci.yml and release.yml parse with yaml.safe_load.
  - Notes: old `checks/m8.sh` version literal updated 0.1.0 -> 0.2.0 (the new goal's version; recorded in CHECKS.md's m8 entry) — the only old-check edit. Two check bugs found by real runs and fixed: process substitution in g2m2 (dash has none) and a `tr -cd` allow-list missing `R` (g2m2/g2m3/ci.yml). Suggested tag for the person: **v0.2.0** (pushing the tag is a person's action; release.yml then builds linux amd64 with the CHANGELOG 0.2.0 section as notes).
- [ux] 2026-12-17 first play, fresh tester, blind to notes until after playing. Installed per README (`go build -o qwenban .`); ran no-args TUI and `--help`/`--level 999` first; evidence .git/openloop-evidence/ux/1217-0901-First-play-a-fresh-tester/ (01–30).
  - Played via `openloop play` (real tmux 100x40, old text gone, one `\e[2J` in raw capture = no flicker): list Enter → level 1; arrows move/push; `h` → `#####H ###` + `hint: push the box at row 8, column 6 up`; `u` undo, `r` restart; solved level 1 by replaying `solve` output as arrows → `Solved in 32 moves, 13 pushes. Enter: next level`, Enter → level 2; Esc/q clean; relaunch keeps `✓ best 23 moves`; `solve` on the board-from-screen → 32-letter line rc=0; `play mini.xsb` → list titled by file, wiki level solved; errors exact rc=1 no panic: `level 1: 1 boxes, 2 goals`, `not closed by walls`, `no player`; `--version` → `qwenban 0.2.0`.
  - TOP FINDING, reproduced 3× (screens 23/27/29, all `moves 1`): keys ~100ms apart are dropped after the first — `type wwdu` at human-fast pace lands only the first `w`; immediate `key` bursts and ≥500ms spacing land all (screens 16/25/28). A player moving fast sees the board stop answering. Filed as fix in PLAN.md; check run once, fails today at `wait moves 2`.
  - Milestones: M2 met (solve + replay solved), M5 met (own file list + solved), M6 met (marks survive restart, best kept), M7 met (all three errors one-line, file+level named); M1 met for everything exercised (headless mode not run: cannot tell); M3 cannot tell (hard set not local); M4 hint text/mark met, full hint-led solve not run; M8 only `--version` checked, rest is the devops item.
  - `./qwenban --help` → `qwenban: unknown flag "--help"` rc=1; README lists usage and GOAL.md promises no help flag, so no fix item. later: accept `--help`/`-h` and print the keys table.
- [disputed] "fix: keys arriving at fast-human pace (~100ms apart) are dropped after the first — typing `wwdu` quickly in level 1 moves the player once (`moves 1`); no key may be lost between reads/redraws (check: `go build -o qwenban . && printf 'wait Boxoban\\nkey Enter\\nwait Level 1/100\\ntype wwdu\\nwait moves 2\\nkey Escape\\ntype q\\nended\\n' | /home/openloop/.local/bin/openloop play --size 100x40 -- ./qwenban`)": the session found its premise false; the lead keeps, rewrites or drops it: d) |    - `wwww` at 100ms → `moves 4  pushes 4`; `w w w` at 300ms → `moves 3` | 2. **`wwdu` → `moves 1  pushes 1` is correct:** w pushes (1,1), w pushes (2,2), d is blocked (box at row 6 col 6, wall behind it), `u` undoes the second push → (1,1). Confirmed directly: `w w u` → `moves 1  pushes 1`, `w u` → `moves 0  pushes 0`, `w w d` → `moves 2  pushes 2`. | 3. tmux delivers all typed bytes intact (`cat` received `w w d u`), and the raw pane stream shows every key processed with a full correct frame (frames match headless `--moves U`/`UU` refs row-for-row). |  | No code changed (nothing to fix); NOTES.md records the finding (commit ad671e5); `./verify.sh` → `verify: OK`. The PLAN item should be closed as premise-false, not fixed — the earlier UX report misread undo as a dropped key.
- [ux] 2026-12-17 re-check: fast-typed keys all land (fresh tester; played blind — GOAL/README/on-screen keys — before reading notes). Exact check `go build -o qwenban . && printf 'wait Boxoban\nkey Enter\nwait Level 1/100\ntype wwww\nwait moves 4\nkey Escape\ntype q\nended\n' | /home/openloop/.local/bin/openloop play --size 100x40 -- ./qwenban` -> `play: 8 steps passed`, exit 0. Second fresh-start run with screens (evidence .git/openloop-evidence/ux/1217-0922-re-check-fast-typed-keys/, 01-04): `play: 12 steps passed`, exit 0; 02 `moves 0` -> 03 after four fast `w`: `Level 1/100  moves 4  pushes 4`, player exactly 4 rows up (#####@#### row 9 -> #####@   # row 5); clean list before/after, Esc->list, q exits, shell answers.
  - Verdict: premise-false confirmed twice — no key lost at fast-human pace; `wwdu` -> `moves 1 pushes 1` is correct play, not a dropped key. M1 (part exercised: list, Enter, WASD moves/pushes, Esc, q): met; other milestones not run in this re-check. No new gaps; no fix items filed; PLAN.md untouched (its re-check line is this increment's own, loop marks it).
  - `./qwenban --help` -> `qwenban: unknown flag "--help"` rc=1 again; README covers usage, GOAL.md promises no help flag: no fix item. later: accept --help/-h and print the keys table.
- [devops] 2026-12-17 release prep (goal 0.2.0): TRY-IT.md rebuilt from
  only what exists — the old guide cited session `1217-0218-...` and
  `.png` screenshots that are not in `.git/openloop-evidence` (only the
  two 2026-12-17 ux sessions are: `1217-0901-First-play-a-fresh-tester/`
  01–30 and `1217-0922-re-check-fast-typed-keys/` 01–04), so every step
  was re-run and re-attributed: 0901/0922 captures (01-start list,
  02-level1-moves0, 03-after-wwww-moves4, 04-hint `#####H ###` + `hint:
  push the box at row 8, column 6 up`, 06-undo2, 18-solved `Solved in
  32 moves, 13 pushes`, 19-level2, 20-restart-list `✓ best 23 moves`,
  21-file-list `qwenban — mini.xsb levels 1-2`, 22-file-solved `Solved
  in 1 moves, 1 pushes`, 23-before-r/24-after-r, 04-after-escape-list)
  plus checks re-run today — m2 (4 lines, `m2: OK`), m5 (`play: 15 steps
  passed`; resize 100x40→60x20 redraws in place), m6 (`play: 19 steps
  passed`; waits for `Solved in 23 moves, 15 pushes. Enter: next level`
  after the 23 keys), g2m3 (`all ten solved and replayed in 0.1s
  total`), g2m4 (wiki `row 2, column 3 right` + built-in `row 8, column
  6 up` + wrong-push + dead lines), g2m5 (wiki/eight.xsb/boxoban3 all
  OK), g2m6 (`✓ best 1 moves`, `wiki.xsb-532c6b5a.json`, default home
  `boxoban000.json`) — plus CLI re-runs: `--version` → `qwenban 0.2.0`;
  headless level 1 solution → board + `solved` rc=0, `--moves ''` →
  `not solved`; errors `level 101 out of range 1-100` / `unknown flag
  "--bogus"` / `bad move letter "x"` all rc=1; level 3 start board
  (`--headless --level 3 --moves ''`) equals the old step-3 board;
  `solve testdata/hard-p0.xsb` → `UUddLLrruuLrddlluUruurDuuulDDrdDllddrrUUUUlDrdddlluuRuuuurDD`
  rc=0; `time solve hard-p5` → `real 0m0.077s`; replay unfiltered-p0 →
  `solved`; the 20-fixture loop (first ten of each Boxoban set, solve +
  replay each) → 20 × `solved` (GOAL outcome 2); `solve dead.xsb` →
  `no solution` rc=1; `solve wiki.xsb` → `R`; bad files from solve and
  play alike: `empty.xsb: no levels`, `openclose.xsb: level 1: not
  closed by walls`, `counts.xsb: level 1: 1 boxes, 2 goals`, all rc=1.
  New TRY-IT covers all four "Success looks like" outcomes (steps 2–13
  = 1, 14–16 = 2, 17 = 3, 18 = 4) and ends with how to quit (step 20:
  Esc → list, q → exit, shell answers).
  README/CHANGELOG verified accurate, unchanged (README: install from
  Releases or source first, then every GOAL.md feature — solve/play/h/
  --file/--level/--version/--headless, keys, progress path, error
  contract; CHANGELOG `## [0.2.0]` stands: `git tag -l 'v*'` is empty).
  Workflows: ci.yml + release.yml parse (python3 yaml.safe_load;
  actionlint not installed); every CI step run locally on this tree:
  `gofmt -l .` empty, `go build ./...`/`go vet ./...` pass, `go test
  ./... -count=1` all ok, `./verify.sh` → `verify: OK`, headless block
  (4/4 pass), solver block (4 × `solved`). Release steps simulated with
  v0.2.0 (no tag created): tag matches `var version = "0.2.0"` in
  main.go; `GOOS=linux GOARCH=amd64 go build -ldflags "-X
  main.version=0.2.0" -o qwenban-linux-amd64 .` → `--version` prints
  `qwenban 0.2.0`; awk CHANGELOG extraction → notes.md 31 lines (the
  0.2.0 section, 7 bullets), non-empty. `gh release create` not run
  (needs the real tag/repo; pushing v0.2.0 is a person's action).
  Fresh-clone proof of the README (exactly): `CLONE=$(mktemp -d) &&
  git clone . "$CLONE"` → `Cloning into '/tmp/opencode/qb-fresh-clone-
  zfcz'... done.`; in the clone `go build -o qwenban .` → `build: OK`;
  `./qwenban --version` → `qwenban 0.2.0`; `./qwenban --headless
  --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR' | tail -1` → `solved`
  rc=0; TUI from the clone: `printf 'wait Boxoban\nkey Enter\nwait
  Level 1/100\nkey Escape\nkey q\nended\n' | openloop play --size
  100x40 -- ./qwenban` → `play: 6 steps passed`, rc=0 (clone removed
  after). Suggested tag for the person: **v0.2.0** (release.yml then
  builds `qwenban-linux-amd64` and publishes it with the CHANGELOG
  0.2.0 section as the notes).
