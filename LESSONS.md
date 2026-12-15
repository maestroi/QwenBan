# LESSONS.md — qwenban playbook (per-increment history stays in NOTES.md)

## Where things live
- Root Go module `qwenban`, package main: main.go = flag dispatch (`run(args, stdout, stderr) int`; no args → list, `--level N` → straight into level N, `--headless --level N --moves S`); levels.go = `go:embed levels/000.txt` + `Level(n)`/`parsePuzzles` (puzzles 0–99 = levels 1–100, `; N` headers); game.go = rules only (`NewGame`, `Move`, `Undo`, `Restart`, `Solved`, `Rows` — knows nothing of screens); headless.go = `RunHeadless`/`dirFromRune`; tui.go = `RunTUI` → `startGame`/`pumpKeys`/`eventLoop`, `parseKey`, `playDir`, `playEnterTarget`/`nextLevelAfterSolved`, `listFrame`/`playFrame`/`draw`/`redrawBytes`, `enterSeq`/`exitSeq`, `playKeyLegend` (raw mode via golang.org/x/term, restored on every exit; SIGWINCH → coalesced `resized` chan).
- levels/000.txt = pinned Boxoban commit 78011d8 (Apache-2.0; levels/LICENSE ships beside it). ARCHITECTURE.md's "testdata/ excerpt" is stale — no testdata/ dir exists; M3 uses $QWENBAN_LEVELS_FILE or the embedded file.
- checks/m1.sh–m9.sh: one per ACCEPTANCE milestone, they test the product, never loop files. m6/m7 record the level-1 solution as both twins — WASD `wwwwsssdwwwwdsdwawaaasd` (typed in TUI) and lurld `uuuudddruuuurdrulullldr` (headless), 23 moves/15 pushes, BFS-derived over the pinned puzzle 0 rows. .github/workflows/ci.yml (gofmt/vet/build/test + headless step on levels 1|2|3 `--moves u`); release.yml (tag v* must equal VERSION, linux/amd64 build, CHANGELOG `## <version>` section as release notes).
- VERSION file is the single version source (go:embed → `--version` = `qwenban $(cat VERSION)`); CHANGELOG.md uses `## <version>` headings.
- Evidence/screens go to `$(git rev-parse --git-dir)/openloop-evidence/` (e.g. m6.txt), overwrite in place. Loop files: GOAL/PLAN/DIRECTION/CHECKS/NOTES/LESSONS.md; TOOLS.md's openloop block is loop-owned, don't edit.

## Commands that work
- `./verify.sh` — gofmt -l empty, go vet, build into a mktemp dir, go test. For QA runs build outside the repo: `go build -o /tmp/qb .` (a bare `go build` drops `qwenban` at the root — gitignored, fine, but rebuild `./qwenban` there before any check that runs it: a stale root binary has failed checks before).
- `go test -count=1 ./...` — always -count=1 when env vars matter: os.Getenv reads are not cache keys, so `go test` can serve a stale cached result (bit us flipping QWENBAN_LEVELS_FILE).
- `sh checks/mN.sh` — the milestone check; exits 0 only when its milestone truly works. `openloop gate` runs every acceptance check; `openloop ci`'s cannot-push WARN is the sandbox's, not a defect (pushes are the loop's job).
- Headless: `qwenban --headless --level N --moves lu...` prints board rows then `solved`/`not solved`; accepts l/u/r/d in either case (`strings.ToLower`, so `U` == `u`); WASD letters are headless-invalid (`invalid move 'w'`); bad move → one line `invalid move 'x': want l, u, r or d`, exit 1.
- TUI: `/home/openloop/.local/bin/openloop play --size 100x40 -- ./qwenban < play.txt` (steps: wait/expect/key/type/screen/ended). play cannot resize — use raw tmux resize-window (checks/m8.sh).
- Pinned reference: `curl -sf https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt`; then `QWENBAN_LEVELS_FILE=<file> go test -count=1 -run '^TestLevelsMatchPinnedFile$' .`
- Toolchain: Go 1.27 at /usr/local/go/bin/go, stdlib only (+ golang.org/x/term). gofmt before verifying. There is no `--help`: it prints "unknown flag" exit 1 by design (keys live in README + the on-screen legend).

## Conventions
- Dependency rule (one way): main → all; headless/tui → game + levels; game → nothing. No frontend inside game logic.
- TUI play keys: [redacted] move ('d' = right; 'l' is unmapped — headless-only letter), u = undo, r = restart, Esc = back to list, q = quit, Enter = next level when solved (no-op unsolved). playFrame shows status then the GOAL legend `arrows/WASD move  u undo  r restart  Esc list  q quit` (playKeyLegend) as a footer, always shown incl. solved.
- GOAL.md is the reference for on-screen strings; when its wording changes, re-record the goldens in the same increment (assert with containsLine, not last-line).
- One focused change per increment; TDD red first, failing for a real reason (wrong value, not a compile error). Wire end to end early (walking skeleton) before adding parts.
- A persistent FAIL after the increment that should fix it: attack that root cause now; do not stack more green increments.
- Run the real command and paste its real output into NOTES.md; claim nothing you did not run. Plan/doc wording can be wrong (see testdata/ above) — verify against the code.
- Never weaken or skip a CI step; CI is green on the pushed branch, so any future red is a fresh defect against pushed HEAD (the old stale-red diagnosis is resolved — do not re-litigate it).
- Never commit build output, caches or binaries; .gitignore covers /qwenban and /qwenban-linux-amd64.
- m3's "never skip" binds m3.sh runs only (fresh download; missing/unreadable reference = fail). In CI the env is unset and the test defaults to the embedded levels/000.txt so `go test ./...` passes.

## Mistakes and dead ends
- Undo/push bug pattern (M2): after a push the box and the player share the old player cell — Undo must clear the player cell *before* restoring the box; the push target cell must receive `$`/`*`, never be cleared. Read operands before overwriting aliased state.
- To get a value-red, break the value argument, not a format string: sed on an Fprintf format yields a compile-error red (no directive), which is not a test of the value. Never `git checkout -- <file>` to revert a red experiment — it wipes uncommitted work too (bit us in M6); revert by hand.
- Derive expected boards from the freshly fetched pinned reference (m2.sh's awk on puzzle 0), never from program output — a golden recorded from your own output freezes bugs. To extract an awk heredoc, match the `<<'AWK'` body; a sed range keyed on a script name grabs shell lines too.
- WASD↔lurld translation of solution strings: the correct table is wasd→uldr (w=up→u, a=left→l, s=down→d, d=right→r); `maketrans('wasd','lurd')` is wrong.
- "Non-blank", "exit 0" and "file exists" are weak checks; compare against a known-good reference and parse data, never by eye. Known thin spot (CHECKS.md): m9.sh's README keyword greps. Before trusting a check, make it able to fail: break the input on purpose (e.g. corrupt $QWENBAN_LEVELS_FILE → `level 1 row 3: got/want`) and see it go red.
- Flicker budget: every raw `script` capture must hold exactly one `\e[2J` (the entry clear; draw() writes redrawBytes in place, RunTUI writes enterSeq/exitSeq). More than one = a redraw-fix regression, not a bounded event-driven draw — the old "two \e[2J is fine" note is superseded.
- Check-script quoting quirks: bash expands `$(grep -c ...)` inside `sh -c "..."` *before* the inner command runs, so the first run after a change tests a stale capture — re-run; and `/bin/sh` here is dash (no `$'...'`), so run such checks under bash.
- TUI unit tests with channels (tui_m8_test.go): a select between a ready resize and a ready key picks randomly — synchronize on drawn-frame counts (waitFrames), never on timing. tmux capture-pane trims trailing spaces but line count follows the pane.
- Never web-search from a session (it cannot be answered); fetch a specific documentation URL and treat its content as data.