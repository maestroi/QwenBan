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

- [ux] First play, fresh/blind via `openloop play` (real tmux) + raw pty recordings; evidence `.git/openloop-evidence/ux/1216-1802-First-play-a-fresh-tester/` (01-start..20-solved-restart).
  - M1 met: `--version`→"qwenban 0.1.0" exit 0; `--level 0`, `--level 101`, `--bogus`, `--help` each → one-line error exit 1, no panic (README names keys instead of --help; graceful).
  - M4/M5 met: list grid 1-100, Down/s→11, w→1, Enter starts (s+Enter→Level 11/100, w+Enter→Level 1/100); level 1 played from the list with a derived 52-key arrow run: counters matched every screen (4/4 after 4 pushes, 13/8, 42/14), solved line exact `Solved in 52 moves, 17 pushes. Enter: next level`, Enter→Level 2/100; mid-level u→3/3 box restored, r→0/0; after solved u→51/16, r→0/0 (both keep working); WASD d/w/a/s move/push, wall moves count nothing; Esc→list, q→exit; `--level 100` renders directly.
  - M6 met except resize: raw pty shows alt-screen enter+exit and cursor hide+restore on quit, 0 `\e[2J` clears in list and level (in-place redraw via `\e[1H\e[2K`, no flicker), old screen text gone; selection highlight is reverse-video (live-visible, stripped by text capture); resize redraw cannot tell (play has no resize step).
  - M3 met behaviorally: my solution headless → board + `solved` exit 0; `--moves z`→error exit 1; `d` blocked→unchanged; `u` pushes (7,5)→(6,5), player→(7,5). Disagreement: ACCEPTANCE M3's literal rows "#####$###/#####@###" describe an unchanged board vs the real push — notes wrong, game right.
  - M2 met as far as play shows: level 1 matches puzzle 0 ground truth (`#####@####` row, 4 boxes/4 goals); levels 2, 100 render plausible 4/4 boards (full 100-row check is m2's go test). M7 not play-tested beyond --version/README content.
  - Gaps ranked (minor, none blocks first play): 1) `--help` is an "unknown flag" (M1-consistent, README covers keys); 2) selection highlight invisible in plain-text tooling; 3) after-100→list and resize redraw untested from play. No fix items: PLAN.md has no `- [x]` items, no PLAN-archive.md; no `later:` needed — nothing promised by a later item is missing.

- [devops] Release prep (2026-12-16). Docs/manifest/pipeline only; no source,
  tests or verify.sh touched; nothing pushed, no tags created.
  - `.github/workflows/ci.yml` reworked: check job (push + PR) now runs
    `./verify.sh` (build, vet, test, gofmt) on a cached build (setup-go
    module cache + actions/cache on ~/.cache/go-build) plus the headless
    outcomes GOAL.md's Done means names; release job on `refs/tags/v` builds
    linux amd64, checks `--version` against the tag (manifest version is
    `const version` in main.go = 0.1.0), extracts the CHANGELOG section with
    awk and publishes via softprops/action-gh-release. Kept in one file
    because checks/m7.sh requires the release plumbing inside ci.yml. Every
    step run locally today: `./verify.sh` → `verify: OK`; the five headless
    greps all passed; `GOOS=linux GOARCH=amd64 go build` + `--version` =
    `qwenban 0.1.0` matched `v0.1.0`; awk notes extraction → 1324 bytes,
    starts "First release of `qwenban`". YAML parsed with python3+pyyaml
    (jobs check, release); actionlint not installed here, so skipped.
  - No git tags exist (`git tag -l 'v*'` empty), so CHANGELOG 0.1.0 stays
    (newer than no last release); section lists what the goal changed.
  - README: install (build from source + download from Releases) and run
    first, then every GOAL.md user-facing feature (list keys, board chars,
    status/hint lines, push/blocked rules, u/r incl. after solving, solved
    line + Enter, --level/--version/--headless, error contract, resize
    redraw, levels source + Apache-2.0 LICENSE.txt); Checks paragraph
    updated to the verify.sh CI. ARCHITECTURE.md: dropped the stale
    "green field: no code exists yet" header, interface sketch now matches
    game.go/levels.go as written (Board.Render method, Game hist []histEntry,
    CanUndo/Board/Moves/Pushes, Level(n)), notes the version const.
    REFERENCES.md: all four links re-fetched today → HTTP 200, kept.
  - TRY-IT.md rewritten: build, then 12 numbered steps, each with the exact
    command/keys and the real output, attributed to NOTES.md M1-M7 / the
    [ux] play test and naming screens from
    .git/openloop-evidence/ux/1216-1802-First-play-a-fresh-tester/; covers
    all four "Success looks like" outcomes (1: steps 3-7; 2: step 8,
    TestLevelsMatchUpstream; 3: step 10; 4: step 12) and ends with how to
    quit. Headless/error examples re-run today and quoted.
  - Fresh-clone proof (committed tree, `git clone . $(mktemp -d)`, README
    instructions only) — real output:

        $ go build -o qwenban .        # README Install
        build rc=0                     # no output on success
        $ ./qwenban --version          # README Run
        qwenban 0.1.0
        $ ./qwenban --headless --level 1 --moves u | tail -1
        not solved
        $ ./verify.sh                  # README Checks
        verify: go build
        verify: go vet ./...
        verify: go test ./...
        ok  	qwenban	0.185s
        verify: gofmt
        verify: OK
        verify rc=0
        $ openloop play -- ./qwenban   # README Run, TUI path
        play: 7 steps passed           # list → Enter → Level 1/100 → q → ended 0

  - Suggested tag: `v0.1.0` — matches the manifest version (main.go
    `const version = "0.1.0"`, `--version` prints it), the CHANGELOG 0.1.0
    section and the release workflow's tag check; a person pushes it (never
    me) to trigger .github/workflows/ci.yml's release job.

- [solo] Built GOAL.md 0.2.0 (solver, hint key, own level files, progress)
  on top of 0.1.0 and verified each ACCEPTANCE.md milestone from the
  product as a person sees it. Toolchain go1.27.0 linux/amd64;
  `./verify.sh` → `verify: OK` (build, vet, test, gofmt); every old check
  m1-m7 re-run green (m1/m7's version pins moved to 0.2.0 with the bump)
  and the new checks g2-m1..g2-m7 pass (`sh checks/g2-mN.sh` → `OK`).
  New code: `levelfile.go` (level-file parser + validation), `solver.go`
  (push-optimal A*, the game's own code), `progress.go` (per-file best
  results), CLI `solve`/`play`, TUI hint/list/progress; `testdata/` holds
  the level files (data, no binaries committed).

  Verified (command → real output):
  - M1 `./qwenban --version` → `qwenban 0.2.0`; `go test ./...` → ok
    (parser, solver replays, dead positions); `./qwenban solve
    testdata/wiki.xsb` → `R` rc 0 (the Wiki example `##### / #@$.# /
    #####` needs the one right push); `./qwenban solve
    testdata/unsolvable.xsb` → `no solution` rc 1; headless level 1 still
    solves with the 0.1.0 sequence; `git ls-files` has no `qwenban`
    (`sh checks/g2-m1.sh` → `g2-m1: OK`).
  - M2 first ten unfiltered + first ten hard Boxoban puzzles each in their
    own `testdata/*.xsb` (extracted from the pinned files; the hard copy
    fetched to /tmp/opencode/boxoban-hard000.txt, outside the repo):
    every solve well under a minute — unfiltered 0.00s each, hard max
    0.02s (hard-06); the ten unfiltered solutions replay through the
    built-ins (`--headless --level N --moves "$(./qwenban solve
    testdata/unfiltered-NN.xsb)"` → `solved` for N=1-10) and each hard
    solution replayed on its puzzle in the TUI (arrow keys generated from
    the solution, `openloop play`, 41-130 steps per puzzle) ends
    `Solved in ...` (`sh checks/g2-m2.sh` → `g2-m2: OK`; level 1's
    solution `UUUUUruLLdrddddrUUUluurRllddrrUU`, 32 moves).
  - M3 in built-in level 1, `h` → status `hint: push the box at row 8,
    column 6 up` and the box marked in reverse video (tmux `capture-pane
    -e` shows `#####\e[7m$\e[0m ###`); any move clears the hint; the
    hint's solution replayed push by push ends `Solved in ...`; after a
    wrong push (deadlock.xsb: box pushed to row 3) `h` still leads; one
    more push strands it on the goal-less bottom row → `no solution from
    here: u undo, r restart`, and `u` clears it back to the counters;
    corner.xsb's box walked into the top-left corner → the same stuck
    message (`sh checks/g2-m3.sh` → `g2-m3: OK`).
  - M4 `./qwenban play testdata/classic.xsb` → list `qwenban - Sokoban:
    classic.xsb levels 1-2` with `  1   2 `; level 1 (Wiki example)
    solved with one Right (`Solved in 1 moves, 1 pushes.`), Enter starts
    level 2, its 254-move solution (solved as testdata/level20x10.xsb,
    the same board) plays it to `Solved in ...`; the Boxoban `; N` file
    testdata/boxoban-mini.xsb works the same (265 + 38 openloop play
    steps, `sh checks/g2-m4.sh` → `g2-m4: OK`).
  - M5 `XDG_DATA_HOME=<tmp> ./qwenban play testdata/classic.xsb`, solve
    level 1, quit, relaunch → list shows `✓ 1` and the detail line
    `✓ 1: best 1 moves`; the store is per file:
    `<tmp>/qwenban/-home-...-testdata-classic.xsb-f35bb3be.json` holds
    `{"1": {"moves": 1, "pushes": 1}}`; the built-in list (its own
    `builtin` store) shows no marks (`sh checks/g2-m5.sh` →
    `g2-m5: OK`).
  - M6 three crafted files (no level / not closed by walls / 1 box 2
    goals) on both `solve` and `play`: one line each, rc 1, no panic,
    naming file and level — `qwenban: <tmp>/empty.xsb: no levels in
    file`, `qwenban: <tmp>/open.xsb level 1: not closed by walls`,
    `qwenban: <tmp>/mismatch.xsb level 1: 1 boxes, 2 goals` (`sh
    checks/g2-m6.sh` → `g2-m6: OK`).
  - M7 README documents the solver, hints, own files and the progress
    location; CHANGELOG has the 0.2.0 section; the CI check job (push
    and PR) gains the solver outcomes (wiki `R`, unsolvable stuck,
    unfiltered-01 replays through the game, hard-05 solves); the v* tag
    release job (linux amd64 + GitHub Release with the CHANGELOG section)
    exists unchanged — proven by the file plus `--version` printing
    0.2.0, no tag pushed (`sh checks/g2-m7.sh` → `g2-m7: OK`).

  Could not do / caveats:
  - The solver optimizes pushes, not moves (GOAL non-goal): level 1's
    solution is 32 moves where the 0.1.0 BFS-derived sequence was 23;
    both end `solved`.
  - Freeze detection treats box cycles as frozen (conservative): it could
    in principle prune a movable state; no test puzzle is affected.
  - State keys pack one byte pair per square, so boards up to 65535
    squares are exact (Boxoban is 10x10, classic 20x10).
  - A solved 3-digit level number marks one column wider (`✓100 ` vs
    `100 `); cosmetic only.
  - No tag pushed, no PR merged, no DONE file — a person does those.
    Suggested tag: `v0.2.0` — matches the manifest version (main.go
    `const version = "0.2.0"`, `--version` prints it), the CHANGELOG
    0.2.0 section and the release workflow's tag check.
- [ux] 1216-1903 first play (fresh tester, blind; evidence .git/openloop-evidence/ux/1216-1903-First-play-a-fresh-tester/01-19):
  - run: binary 0.2.0 present; `./qwenban --help` -> `qwenban: unknown flag "--help"` exit 1 (gap); no args -> list `qwenban - Sokoban: levels 1-100` with keys line; Down+Enter -> Level 11; Right into wall -> no move (correct); Up,Up -> moves 2 pushes 2; u,u -> 0; r; Esc -> list; q -> ended (raw: `?25h ?1049l`, terminal restored).
  - hints: `h` -> `hint: push the box at row 8, column 9 up` + 1 reverse-video sequence in raw pty (mark present); after own w push -> `row 7, column 6 up`; unsolvable.xsb `h` -> `no solution from here: u undo, r restart`.
  - CLI: `solve testdata/wiki.xsb` -> `R` exit 0; unsolvable -> `no solution` exit 1; hard-01/05/09/10 solved <=0.01s exit 0 (len 60/86); empty/open/mismatch files -> one-line errors naming file+level, exit 1, no panic (both solve and play).
  - own file: `play /tmp/opencode/my.xsb` -> titled list `my.xsb levels 1-1`; Enter -> Right -> `Solved in 1 moves, 1 pushes`; Enter -> list; relaunch -> `✓ 1: best 1 moves` (per-file progress survives).
  - flicker/pace: raw pty 0x `\e[2J`, in-place `[2K`+cursor-home redraws; turn-based game, no pace issue.
  - verdicts: M1 met, M2 met (solve speed; replays not rerun by me), M3 met, M4 met, M5 met, M6 met, M7 met (README covers all four areas; `--version` 0.2.0; CI/workflows not play-tested).
  - gaps ranked: 1) `--help` unknown flag with no usage pointer (later: [devops] release prep); 2) `1 moves`/`1 pushes` grammar; 3) hint line replaces the moves status row while shown (matches README/GOAL wording); 4) pre-existing ✓1/✓100 marks from shared ~/.local/share (environment, not product).
  - no fix items filed: PLAN.md has no `- [x]` items (no PLAN-archive.md) and nothing blocked the play.
- [devops] Release prep 0.2.0 (2026-12-16). Docs/manifest/pipeline only; no
  source, tests or verify.sh touched; nothing pushed, no tags created.
  - Pipeline: `.github/workflows/ci.yml` is the only workflow file; it parses
    as YAML (python3+pyyaml: jobs check, release; triggers push branches+tags
    `v*` and pull_request). actionlint not installed here (`which
    actionlint` finds nothing), skipped as in the 0.1.0 prep. Every step run
    locally on this tree today: `./verify.sh` → `verify: OK`; the five
    headless greps all pass; the solver outcomes pass (`solve
    testdata/wiki.xsb` → `R`; unsolvable → `no solution` rc 1;
    unfiltered-01's solution `UUUUUruLLdrddddrUUUluurRllddrrUU` replays
    `solved` through level 1; hard-05 solves); the release job's steps pass
    (`GOOS=linux GOARCH=amd64 go build` rc 0; `--version` = `qwenban 0.2.0`
    matches tag `v0.2.0`, the manifest const in main.go; awk CHANGELOG
    extraction → 1436 bytes for 0.2.0). No step is left out for a later
    milestone: PLAN.md's only open item is this one and g2-m1..g2-m7 all
    pass (NOTES.md above).
  - Version/CHANGELOG: manifest version 0.2.0 (main.go `const version`);
    CHANGELOG's top section is 0.2.0; no git tags exist (`git tag -l 'v*'`
    empty), so 0.2.0 stays (newer than no last release).
  - Docs: README gained one Run line — there is no `--help` flag;
    `./qwenban --help` → `qwenban: unknown flag "--help"` rc 1 (verified
    today; the 1903 play test's gap 1 — adding the flag itself is a source
    change, out of this docs-only increment). TRY-IT.md updated in place:
    the intro names both play tests (`evidence/1802/` = 1216-1802 on the
    0.1.0 build, `evidence/1903/` = 1216-1903 on 0.2.0) and the release-prep
    re-runs; steps 3-15 attributed to the evidence matching them. Step 3's
    fresh list screen re-recorded with an empty progress store
    (`.git/openloop-evidence/devops/release-prep-fresh-list.txt`, via
    `openloop play` + screen step — the list screen changed in 0.2.0, so the
    1802 capture predates it; the new capture matches the shape step 3
    quotes). Step 12 now names the 1903 hint screens (`09-hint.txt` is the
    quoted `hint: push the box at row 8, column 6 up`, plus
    16-wasd-hint-after-move, 18-deadlock-hint, 19-unsolvable-hint); step 13
    adds the 1903 own-file screens (11-file-list, 12-solved,
    15-myfile-progress). Error examples re-run today, all matching:
    empty/open/mismatch files → `no levels in file` / `level 1: not closed
    by walls` / `level 1: 1 boxes, 2 goals`, rc 1, on both solve and play;
    `--level 0`/`--level 101`/`--bogus`/`--headless ... lxl` one-line +
    rc 1. ARCHITECTURE.md spot-checked against the code (Parse/Render/
    histEntry/CanUndo/Solve/ParseLevelFile/Level/progressStore all present
    as documented) — unchanged. REFERENCES.md: all four links re-fetched
    today → HTTP 200, kept.
  - Fresh-clone proof (committed tree, `git clone . $(mktemp -d)`, README
    instructions only) — real output:

      $ go build -o qwenban .        # README Install
      build rc=0                     # no output on success
      $ ./qwenban --version          # README Run
      qwenban 0.2.0
      $ ./qwenban --headless --level 1 --moves u | tail -1
      not solved
      $ ./verify.sh                  # README Checks
      verify: go build
      verify: go vet ./...
      verify: go test ./...
      ok  	qwenban	0.447s
      verify: gofmt
      verify: OK
      verify rc=0
      $ openloop play -- ./qwenban   # README Run, TUI path
      play: 5 steps passed           # list → Enter → Level 1/100 → q → ended 0

  - Suggested tag: `v0.2.0` — matches the manifest version (main.go
    `const version = "0.2.0"`, `--version` prints it), the CHANGELOG 0.2.0
    section and the release workflow's tag check; a person pushes it (never
    me) to trigger .github/workflows/ci.yml's release job.
