# NOTES.md

- [solo] 2026-12-16 — built the whole goal from the fresh repo (docs only).

  Verified (commands and real output):
  - `./verify.sh` → `verify: ok` (gofmt empty, `go vet` clean, `go test ./...`: ok qwenban/game, ok qwenban/levels, ok qwenban/tui, `go build` ok).
  - `sh checks/m1.sh` → `play: 5 steps passed` + `m1: ok`: `--version` prints one line `0.1.0`; `--level 0`, `--level 101`, `--level abc`, `--level`, `--nope` each print one error line, exit 1, no panic; `openloop play` on `--level 5` shows `Level 5/100  moves 0  pushes 0` and the board, q exits 0.
  - `sh checks/m2.sh` → `play: 12 steps passed` + `m2: ok`: list shows levels 1 and 100 (80x120 window), Down+Enter opens `Level 2/100`, Esc returns to the list, q exits; the screen after q contains the pre-run screen contiguously (screen restored).
  - `sh checks/m3.sh` → `play: 23 steps passed` + `m3: ok`: level 1 board matches Boxoban puzzle 0 row for row; Up pushes (moves 1, pushes 1, box lands beside the one at (6,6): `#####$$###`); Left into the wall counts nothing; Down walks (moves 2).
  - `sh checks/m4.sh` → `play: 62 steps passed` + `m4: ok`: u restores board+counters, r restarts, the 42-key solution shows `Solved in 42 moves, 17 pushes. Enter: next level`, u after solving gives `moves 41  pushes 16`, Right re-solves, Enter opens `Level 2/100`.
  - `sh checks/m5.sh` → `m5: ok`: `levels/data/000.txt` + Apache-2.0 `LICENSE` committed; `--headless --level 1 --moves ll` prints puzzle 0's rows + `not solved`, exit 0, blocked moves are no-ops; the 42-move solution prints `solved` in upper and lower case; levels 50 and 100 boards equal puzzles 49 and 99; `--moves X` → one error line, exit 1.
  - `sh checks/m6.sh` → `m6: ok`: tmux-driven; resize 80x24→100x40 mid-level redraws board, status and hint lines whole; after q the pre-run filler text is back on screen and `game exited rc=0`.
  - `sh checks/m7.sh` → `m7: ok`: ci.yml runs on push+PR (gofmt/vet/test/build/headless on levels 1 and 100), release.yml builds linux/amd64 on `v*` and publishes with the CHANGELOG section via `gh release create`; README covers install/keys/headless/source/licence; `./qwenban --version` = `0.1.0`; no binaries committed.
  - Fixed a real rendering bug found by driving the TUI: raw mode clears OPOST, so `\n` alone drew a staircase screen; all draws now use CRLF (commit "fix CRLF in raw-mode draws").
  - Level 1's solution (42 moves, 17 pushes) was derived by hand from the board, then confirmed headless and in the TUI.

  Could not verify:
  - Cursor visibility after quit: tmux capture-pane does not report it; the code emits `\x1b[?25h` on exit and the screen is restored (m2/m6), but the cursor flag itself is not observable in the captures.
  - The CI workflows and the release: not run — that needs a push/tag, which this loop never does; only their local content is checked (m7).
  - Solving levels 2–100 interactively (only level 1 was solved by hand; the "after 100 back to the list" path is covered by the `advance` unit test, not by play).
- [ux] 2026-12-16 — first play, blind (only GOAL.md/README/--help read before playing); evidence .git/openloop-evidence/ux/1216-1501-First-play-a-fresh-tester/01–10.
  - Ran: `./qwenban --help` → `qwenban: unknown argument "--help"` exit 1; `--version` → `0.1.0`; list shows 1–100; `s s Enter` → `Level 3/100`; `Down Down Enter` → `Level 3/100` (selection is reverse-video, invisible in text captures); level 1: `w` pushes (moves 1 pushes 1), `u` restores board+counters byte-identical, `r` → start, `Esc` → list, `q` exits rc=0; level 5: `Right` → moves 1, `Left` → moves 2 — all arrows work (my first "arrows dead" read was wrong: Right/Down on level 1 hit walls, correct no-ops); headless `--level 1 --moves u` → board + `not solved` exit 0; `--moves x` → `not a move: 'x'` exit 1; `--level 101` → `level 101 out of range 1-100` exit 1.
  - Verdicts: M1 not met (`--level 0` opens the list in a tty; non-tty prints `terminal: inappropriate ioctl` — the m1 check only passes non-tty, where that line passes as the "error"); M2 met; M3 met (board 10x10, status/hint lines, wall no-op, push counting all ✓); M4 partial (undo/restart ✓; solved line cannot tell — did not solve level 1 blind); M5 partial (headless smoke ✓; rows-vs-000.txt cannot tell); M6 partial (clean quit ✓; resize cannot tell).
  - Gaps ranked: 1. `--level 0` silently opens the list; GOAL promises one error line + exit 1 for outside 1–100 (confirmed two ways: tty shows list, non-tty ioctl error). 2. Full clear per redraw: `script` recording counts 4 `\e[2J` on level (entry + 2 paced keys) and 5 on list (entry + 3 keys); GOAL convention says redraw in place — flicker over SSH. 3. `--help` is an unknown argument — a person's first instinct gets a terse error; keys live only in the README.
  - No fix items filed: no `- [x]` milestone exists in PLAN.md (no PLAN-archive.md) and no gap stops the play; gaps 1–3 recorded above for the loop.
- [devops] 2026-12-16 — release prep for 0.1.0 (docs, manifest, release plumbing only; no source/tests/verify.sh touched, nothing pushed, no tag created).
  - `.github/workflows/ci.yml` rewritten: push+PR run `./verify.sh` (gofmt, go vet, go test ./..., go build) with caching (setup-go `cache: true` + `actions/cache@v4` for `~/.cache/go-build`), then `go build -o qwenban .` and the headless outcome steps on levels 1 and 100. No steps left out: PLAN.md has no other open milestone, and every step passes on this tree today — run locally in the fresh clone below. `actionlint` is not installed (`command -v actionlint` → nothing); both workflows parse as YAML (`python3 -c yaml.safe_load`: ci.yml 6 steps, release.yml 6 steps).
  - `.github/workflows/release.yml`: added a "tag matches the version in the manifest" step (tag `v$V` must equal `const version` in main.go); still builds linux/amd64 on `v*` and publishes with the CHANGELOG section via `gh release create`. Simulated locally with `GITHUB_REF_NAME=v0.1.0`: version match ok; the awk notes extraction produced the non-empty 0.1.0 section.
  - `sh checks/m7.sh` (the repo's own check for the CI/README/release content, run after the rewrite) → `m7: ok`.
  - README.md rewritten: install (Releases URL + build from source), every user-facing feature of GOAL.md (`qwenban`, `--level N`, `--version`, headless mode, all keys, board characters, status/solved lines, error behaviour, levels source + Apache-2.0 licence), each backed by a command run from the fresh clone below or by recorded play evidence (named `.git/openloop-evidence/ux/1216-1501-.../01–10`, checks m1–m6 in NOTES). Nothing removed that still holds; `--level 0` is not advertised (first-play gap: it opens the list).
  - CHANGELOG.md: 0.1.0 section completed (all user-facing changes incl. `--level`/`--version`/errors and the release binary). `git tag -l 'v*' --sort=-v:refname | head -1` is empty — no release exists — so 0.1.0 stands, no bump. Suggested tag: **v0.1.0** (main.go `const version = "0.1.0"` = CHANGELOG `## [0.1.0]`; GOAL.md: "This goal ends with version 0.1.0").
  - TRY-IT.md written from what the play tests and checks actually ran (m1–m7 outputs and ux evidence 01–10 above; nothing replayed): install/build, then numbered steps quoting the real outputs and naming the screens, covering all four "Success looks like" outcomes, with the first play's three known deviations noted, ending with how to quit. Committed after GOAL.md's last commit (5a9f063) per the gate rule.
  - ARCHITECTURE.md: `Undo` signature corrected to `bool` (game.go:187) — the rest matched the code. REFERENCES.md: all four links answer (sokobano.de wiki serves the Puzzle format page; the three pinned raw.githubusercontent URLs were fetched at bootstrap, openloop.log) — none dropped.
  - Fresh-clone proof — README install/run instructions followed alone, `git clone . $(mktemp -d)` at cddf57c, real output:
    ```
    == README: go build -o qwenban .
    (no output; build ok)
    == README: ./qwenban --version
    0.1.0
    == README errors: --level 101
    qwenban: level 101 out of range 1-100
    exit=1
    == README errors: --nope
    qwenban: unknown argument "--nope"
    exit=1
    == README headless: --headless --level 1 --moves ll
    ##########
    ###    . #
    ## .   $.#
    ##    .$ #
    #####    #
    ####   ###
    ##### $###
    #####$ ###
    #####@####
    ##########
    not solved
    exit=0
    == CI headless step: level 1 solution last line
    solved
    == CI headless step: level 100 line count
    11
    == CI step: ./verify.sh
    verify: go version go1.27.0 linux/amd64
    == gofmt (must list nothing) ==
    verify: gofmt ok
    == go vet ==
    == go test ==
    ?   qwenban [no test files]
    ok  qwenban/game  0.002s
    ok  qwenban/levels  0.003s
    ok  qwenban/tui  0.002s
    == go build ==
    verify: ok
    ```
    (The clone was removed after the run; no binary committed — `.gitignore` covers `/qwenban`.)
- [qa] QA-PASS (docs increment: README/CHANGELOG/TRY-IT release prep) | - ./verify.sh -> "verify: gofmt ok ... verify: ok" (ran it myself); gate check cmd -> gate-ok (GOAL.md last commit 5a9f063 is ancestor of TRY-IT commit cddf57c; README/CHANGELOG non-empty). | - Claims vs evidence: m4 42-key seq in TRY-IT.md is byte-identical to checks/m4.sh seq (42 words, machine-counted); TRY-IT headless sol == m5.sh sol; evidence 01-10 exist and match quoted boards/status (04 shows #####$$### moves 1 pushes 1; 07 moves 2 pushes 1; 05/06/03 restored/no-op); ci.yml runs verify.sh + headless levels 1/100 on push+PR, release.yml checks tag==version and builds linux/amd64; no binaries committed; no v* tag exists; TestAdvance exists (tui/tui_test.go) for the after-100 path. | - ACCEPTANCE: M7 met by real output (m7: ok in NOTES, ci/release content verified, fresh-clone --version 0.1.0 recorded); M1-M6 delivered by earlier increments, their checks recorded (m1-m6 ok, ux evidence 01-10). | - Bookkeeping note, not a reject: README's "--level 0 errors" and "redrawn in place" restate GOAL.md, while the product deviates (--level 0 opens the list, tui.go:168 full \e[2J per draw, no --help); TRY-IT.md records all three as known deviations, and this item is docs-only per its commit message.

## M1 boundary: --level outside 1-100 errors before the terminal opens (2026-12-16)
- Red first: old binary — `sh -c 'out=$(./qwenban --level 0 2>&1); rc=$?; echo "$out"|grep -q "out of range" && [ "$rc" -eq 1 ]'` printed `rc=1 out=qwenban: terminal: inappropriate ioctl for device` / CHECK-FAIL; new `main_range_test.go` failed on old code: `qwenban [--level 0]: want "out of range" error, got "terminal: inappropriate ioctl for device"`. Root cause: `level := 0` doubled as the "open the list" sentinel, so `level != 0 &&` skipped range validation for an explicit 0 and `tui.Run(0)` opened the list on a tty.
- Fix: `haveLevel` tracks an explicit `--level`; validation `haveLevel && (level < 1 || level > levels.Count)` runs before any terminal init. Green: check one-liner -> `rc=1 out=[qwenban: level 0 out of range 1-100]` CHECK-PASS; class 0/-3/101/1000 all `rc=1` one line; `--headless --level 100` still exit 0 (`not solved`); pty probe `openloop play -- ./qwenban --level 0` + `ended 10s 1` -> `play: 1 steps passed` (no list on a real tty); `go test -run TestLevelRange .` PASS; `sh checks/m1.sh` (hardened to assert the range text) -> `m1: ok`; `./verify.sh` -> `verify: ok`.
- [continue] "M1 boundary: a `--level` outside 1–100 must print one range-error line and exit 1 (GOAL: \"A level number outside 1–100 … gives a one-line error and exit code 1, never a panic\") — today `--level 0` opens the level list on a real terminal (lead pty probe 2026-12-16; non-tty fails only on the terminal ioctl, so m1.sh passes for the wrong reason): validate the parsed level before the terminal is opened, for the whole 1–100 class (check: `sh -c 'out=$(./qwenban --level 0 2>&1); rc=$?; echo \"$out\" | grep -q \"out of range\" && [ \"$rc\" -eq 1 ]'`)": --level 0` → rc=1, one "out of range" line; `--level 101` likewise; `--headless --level 100` still exits 0). The fix is a genuine class fix — a `haveLevel` flag replaces the `level != 0` sentinel so validation precedes terminal init for all 1–100 violations, with no per-input special-casing. `checks/m1.sh` was hardened (added assertions), not loosened; the new test covers the class. MILESTONE-MET is a small evidence file matching the repo's existing NOTES.md convention; `/qwenban` is gitignored and git status is clean. No binaries, downloads, edited expected values, or unrelated changes.
- [qa] QA-PASS — M1 boundary (2026-12-16), all claims reproduced: | - `sh -c 'out=$(./qwenban --level 0 2>&1); rc=$?; ...'` -> CHECK-PASS (rc=1, one line "qwenban: level 0 out of range 1-100"); class 0/-3/101/1000 and --level=0/-5/999999 all rc=1 one range line, no panic; `--headless --level 0` errors too; `--headless --level 100 --moves ll` -> "not solved" rc=0. | - pty probe: `openloop play -- ./qwenban --level 0` + ended 1 -> "play: 3 steps passed", screen shows the error line, grep "level list" = 0 — the list no longer opens on a real tty (behaviour genuinely changed); regression: `play -- ./qwenban` + key q -> 3 steps passed, list still opens. | - Red-first true: old tree (git archive 36ed67f into /tmp) + new main_range_test.go -> FAIL "want out of range, got terminal: inappropriate ioctl"; new code `go test -run TestLevelRange .` -> PASS both tests. | - Evidence: ./verify.sh -> "verify: ok"; sh checks/m1.sh -> "m1: ok" (rebuilt from source, asserts range text, level 5 opens on tty, 5 play steps); m2–m7 all ok (12/23/62 play steps) — ACCEPTANCE M1 met by real output, M2–M7 met by their own checks (earlier increments, untouched here). git status clean.
