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
