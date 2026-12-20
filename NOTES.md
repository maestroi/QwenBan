# Notes

- [solo] Verified 2026-12-20, from the product as a person sees it:
  - `./verify.sh` -> `verify: OK` (go1.27.0, gofmt clean, build/vet/test pass).
  - `go build -o qwenban . && ./qwenban --version` -> `qwenban 0.1.0`, exit 0.
  - `./qwenban --headless --level 1 --moves ""` -> the 10 initial rows of level 1, then `not solved`, exit 0 (11 lines).
  - `./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR` -> final board with `*` boxes, then `solved`, exit 0 (23 moves, 15 pushes interactively); lower-case moves give the identical board; `l` vs `L` diff clean.
  - `./qwenban --headless --level 100 --moves rurrDrdLdDuuLUlDDlDldR` -> `solved`; `--moves x` -> `qwenban: invalid move 'x'`, exit 1; `--level 101` -> `qwenban: level 101 out of range 1-100`, exit 1; `--level 0` and `--bogus` likewise one line, exit 1.
  - All 100 levels: Python diff of `--headless --level N --moves ""` against the pinned Boxoban `unfiltered/test/000.txt` (commit 78011d8c...) -> `fails 0 of 100` (also checks/m9.sh).
  - `openloop play` level 1: initial `Level 1/100  moves 0  pushes 0`, Up -> `moves 1  pushes 1`, `u` -> `moves 0  pushes 0`, `q` -> ended 0 (8 steps passed).
  - `openloop play` solve level 1: `Solved in 23 moves, 15 pushes. Enter: next level`, `u` -> `moves 22  pushes 14`, push again -> solved, `r` -> `moves 0  pushes 0` (36 steps passed); Enter after solving -> `Level 2/100  moves 0  pushes 0`; level 100 solve -> `Solved in 22 moves, 9 pushes...`, Enter -> level list (m7, 29+28 steps passed).
  - `openloop play` bare: `> Level 1`, Down -> `> Level 2`, Enter -> `Level 2/100`, Esc -> list, `q` -> ended 0 (11 steps passed); small 40x10 list scrolls so `> Level 16` stays visible.
  - `openloop play` quit from level 1, then `screen`: pre-launch numbered filler and `play-exit-0` / shell prompt, no board or status (restore OK). pty harness: resize 80x24 -> 60x16 redraws with `\x1b[H`, board and status; `q` emits `\x1b[?1049l` + `\x1b[?25h`, exit 0.
  - `openloop gate` -> `gate: every acceptance check passes`. CI headless commands from `.github/workflows/ci.yml` run locally -> `CI-HEADLESS-OK`; release build `GOOS=linux GOARCH=amd64 -ldflags "-X main.version=v0.1.0"` -> `qwenban v0.1.0`; CHANGELOG extraction for v0.1.0 produces the expected notes.
  - Could not verify: pushing a `v*` tag, publishing a GitHub Release, running CI on GitHub, or merging a PR — human actions, never required by any check here. Also, `openloop play` has no resize step, so resize was verified with a pty harness instead of `openloop play`.
- [ux] First play, blind: `go build -o /tmp/opencode/qwenban .` OK; `--help` exit 0, `--version` -> `qwenban 0.1.0`, `--level 101`/`--bogus` one line, exit 1.
- `openloop play --size 100x40 -- /tmp/opencode/qwenban` (evidence 01-03,13-17): list `> Level 1`, Down/Up and `s/S/w/W` all move; Enter -> Level 1, Right/Left into a wall unchanged, Esc -> list, `q` ended 0.
- Solved L1 by arrows (09-11): `Solved in 23 moves, 15 pushes. Enter: next level`; `u` -> moves 22 pushes 14, Right -> solved again, Enter -> Level 2; WASD both cases push (19-20), `r` resets to 0/0 (21).
- `--level 100` by arrows (24-25): `Solved in 22 moves, 9 pushes...`; Enter -> list. Headless: L1 solution -> `solved`, `--moves x` one line exit 1; L2/L50/L100 initial boards 10x10 with 4 boxes/4 goals/1 player.
- Verdicts: M1 met, M2 met, M3 met, M4 met, M5 met, M6 met (u after solve; r after solve not separately re-tested), M7 met, M8 met, M9 cannot tell (no pinned-file diff run by tester), M10 cannot tell (play has no resize step), M11 cannot tell (CI/release not run).
- Gaps: none stopped play; every documented key worked first try. `later:` at 100x40 the list shows only the first ~38 levels before scrolling, so reaching e.g. Level 100 from the list needs scrolling; `--help` prints single-dash Go flags while the README uses `--` (both accepted).
- [solo] Verified 2026-12-20 (0.2.0 goal), from the product as a person sees it:
  - `./verify.sh` -> `verify: OK` (go1.27.0, gofmt clean, build/vet/test pass, now including levelfile/solver/progress tests).
  - `go build -o qwenban . && ./qwenban --version` -> `qwenban 0.2.0`; `--help` lists `qwenban solve <level-file>` and `qwenban play <level-file>`.
  - `qwenban solve trivial.xsb` (##### / #@$.# / #####) -> `R`, exit 0; unsolvable `##### / #@# # / #$ .# / #####` -> `no solution`, exit 1.
  - First ten `unfiltered/test/000.txt` and `hard/000.txt` puzzles (pinned commit 78011d8c…), each in its own `.xsb`: all solved, hard worst 0.08s (unfiltered worst 0.01s); unfiltered solutions replayed via `--headless --level N --moves <solution>` and lower-cased to `solved`, hard solutions replayed by an independent Python simulation (checks/v2-m3.sh).
  - `openloop play` level 1: `h` -> board with `#####H ###` and status `hint: push the box at row 8, column 6 up`; hints after own moves, then the 23-move solve ends `Solved in 23 moves, 15 pushes. Enter: next level`; `Up Up Up Right Down` + `h` -> `no solution from here: u undo, r restart`, then `u u` + `h` -> a hint again (checks/v2-m4.sh).
  - `openloop play` `qwenban play levels.xsb`: list titled `levels.xsb`, `Select a level (1-2)`, Enter -> `Level 1/2`, `Right` -> `Solved in 1 moves, 1 pushes…`, Enter -> `Level 2/2`; same for a `.txt` file with `; N` headers; a 20x10 `.sok` file with eight `$` and eight `.` shows a 20-wide, 10-high board at `moves 0` (checks/v2-m5.sh).
  - Progress: with fresh `XDG_DATA_HOME`, solving custom level 1 (1 move) then relaunching shows `> Level 1 ✓ best 1 moves` and a JSON file exists under `$XDG_DATA_HOME/qwenban/`; a different file shows no marks; with `XDG_DATA_HOME` unset and `HOME` fresh, the mark persists under `~/.local/share/qwenban/` (checks/v2-m6.sh). Built-in level 1 solved interactively (23 moves) also shows `Level 1 ✓ best 23 moves` on relaunch.
  - Bad files via both `play` and `solve`: empty -> `qwenban: empty.xsb: level 1: no levels in file`; open -> `… level is not closed by walls: the player can reach the border`; box/goal mismatch -> `… 1 boxes but 0 goals`; all one line, exit 1, no panic (checks/v2-m7.sh).
  - `sh checks/v2-m8.sh` -> `v2-m8: OK` (version 0.2.0, CI solver outcome first three of each set run locally, release tag guard accepts v0.2.0/rejects v0.1.0, CHANGELOG extraction OK). Release build `GOOS=linux GOARCH=amd64 -ldflags "-X main.version=v0.2.0"` -> `qwenban v0.2.0`.
  - Full gate: all 19 checks pass — `checks/m1.sh` … `m11.sh` (m11 version updated to 0.2.0) and `checks/v2-m1.sh` … `v2-m8.sh`.
  - Could not verify: pushing a `v*` tag, publishing a GitHub Release, running CI on GitHub, or merging a PR — human actions, never required by any check here.
- [devops] Release prep 2026-12-20 (commit e3d8d1b, docs and workflows only, no source/tests/verify.sh changes, no tag created, nothing pushed):
  - CI (`.github/workflows/ci.yml`): added `./verify.sh`, `actions/setup-go` `cache: true` and an `actions/cache` Go-build cache; kept the explicit `go build`/`go vet`/`go test ./...`/`gofmt -l` and headless smoke steps. Each run locally: `go build` OK, `go vet ./...` OK, `go test ./...` OK, `gofmt -l` empty, `./verify.sh` -> `verify: OK`, headless `l`/`L` and empty/`d` diffs exit 0.
  - Release (`.github/workflows/release.yml`): added a guard that fails a `v*` tag not matching `var version` in `main.go`, before building; kept linux/amd64 build with `-X main.version=${GITHUB_REF_NAME}` and CHANGELOG-section extraction as release notes. Run locally with `GITHUB_REF_NAME` exported: `v0.1.0` -> `release: tag v0.1.0 matches version 0.1.0 in main.go` (exit 0); `v0.2.0` -> `release: tag v0.2.0 does not match version 0.1.0 in main.go` (exit 1); extraction for `v0.1.0` wrote 1046 bytes starting `First release.`; release build -> `qwenban v0.1.0`.
  - Both workflows parsed as YAML with PyYAML (`YAML OK`); `actionlint` is not installed here, so it was not run.
  - Version: no `v*` tags exist (`git tag -l 'v*' --sort=-v:refname` empty), so the manifest version `0.1.0` (main.go) is already newer than any release and the CHANGELOG `[0.1.0]` section stands. **Suggested tag: `v0.1.0`** (a human pushes it; this session created no tag).
  - TRY-IT steps re-run: list->Enter->solve level 1->`u`->`Right`->Enter level 2->`q` with `openloop play` -> `play: 36 steps passed`; `sh checks/m9.sh` -> `all 100 levels match the pinned Boxoban file` / `m9: OK`; `sh checks/m10.sh` -> `resize redraw and terminal restore OK` / `m10: OK`.
  - Fresh clone, following the committed README alone (`git clone . /tmp/opencode/qwenban-fresh.ag8Zji`, HEAD `e3d8d1b`), real output:
    ```text
    --- git log -1 ---
    e3d8d1b Release prep: CI runs verify.sh with caches, release tag guard, docs and TRY-IT
    --- go build -o qwenban . ---
    build exit=0
    -rwxrwxr-x 1 openloop openloop 2717699 Dec 20 01:07 qwenban
    --- ./qwenban --version ---
    qwenban 0.1.0
    version exit=0
    --- ./qwenban --headless --level 1 --moves "" ---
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
    headless exit=0
    --- ./verify.sh ---
    verify: go version go1.27.0 linux/amd64
    verify: gofmt clean
    verify: go build -o /tmp/opencode/qwenban-verify.KEvW3V/qwenban .
    verify: go vet ./...
    verify: go test ./...
    ok  	github.com/openloop/qwenban	0.002s
    ok  	github.com/openloop/qwenban/internal/game	0.002s
    ok  	github.com/openloop/qwenban/internal/levels	0.002s
    ?   	github.com/openloop/qwenban/internal/tui	[no test files]
    verify: OK
    verify exit=0
    ```
    Interactive startup from that fresh clone with `openloop play` (bare, Down, Enter, `q`) -> `play: 8 steps passed`.
- [ux] First play (fresh XDG_DATA_HOME, built `go build -o /tmp/opencode/qwenban .`): `openloop play -- /tmp/opencode/qwenban` -> 14 steps passed; 01-start.txt shows `Select a level (1-100)`/`> Level 1`, Enter starts Level 1, Right into wall correctly no-op, Esc/q exit clean. Verdict M1: met.
- [ux] Hint: level 1 `key h` -> 03-after-hint.txt `hint: push the box at row 8, column 6 up` with `H` on board; in two.xsb after `type "d"`, `h` -> `hint: push the box at row 3, column 3 down`; unsolvable level `h` -> `no solution from here: u undo, r restart`; `u` restored board. Verdict M4: met.
- [ux] Custom/solve: `solve tiny.xsb` -> `R` exit 0; `solve hard/000.txt` first puzzle -> one-line solution in 0.005s exit 0; `play tiny.xsb` Right -> `Solved in 1 moves, 1 pushes`, relaunch shows `Level 1 ✓ best 1 moves`; two.xsb Down/Enter played Level 2/2, `; N` boxoban.txt played. Verdicts M2: met, M3: cannot tell (only hard #0 and trivial checked, not first tens), M5: met, M6: met.
- [ux] Bad files: empty/open/mismatch/missing via solve and play -> one-line `qwenban: <file>: level 1: ...` exit 1, no panic; unsolvable closed level -> `no solution` exit 1; `--level 101`/`--bogus` one-line exit 1; `--headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR` -> `solved`. Verdicts M7: met, M8: cannot tell (version `qwenban 0.2.0` seen; workflows/CI not inspected).
- [ux] Ranked gaps: none blocking GOAL.md behaviour found in first play; `type "r"` in tiny level correctly restarted (my key mistake, not a defect). later: `✓ best 1 moves` should be singular `best 1 move`; `--help` prints Go single-dash flags though README uses `--level` (both accepted).
- [devops] Release prep 2026-12-20 (docs only: README.md, TRY-IT.md, ARCHITECTURE.md; no source, tests, verify.sh or workflow changes, no tag created, nothing pushed). Workflows were re-verified, not changed:
  - CI (`.github/workflows/ci.yml`, push + pull_request, `actions/setup-go` `cache: true` + Go-build cache): every step run locally in a scratch clone of HEAD — `./verify.sh` -> `verify: OK`; `go build -o qwenban .` OK; `go vet ./...` OK; `go test ./...` OK; `test -z "$(gofmt -l .)"` empty; headless smoke (`not solved` / two `solved` / `l` vs `L` diff) OK; solver smoke (first three of each set, downloaded at pinned commit 78011d8c…) -> `unfiltered puzzle 0: solved (35 moves)`, `1: solved (56 moves)`, `2: solved (35 moves)`, `hard puzzle 0: solved (62 moves)`, `1: solved (55 moves)`, `2: solved (74 moves)`, `solver smoke OK` (0.37s total).
  - Release (`.github/workflows/release.yml`, `v*` tags only): guard run locally with `GITHUB_REF_NAME` exported — `v0.2.0` -> `release: tag v0.2.0 matches version 0.2.0 in main.go` exit 0; `v0.1.0` -> `release: tag v0.1.0 does not match version 0.2.0 in main.go` exit 1; CHANGELOG extraction for v0.2.0 wrote 1229 bytes starting `### Added`; linux/amd64 release build (`GOOS=linux GOARCH=amd64 CGO_ENABLED=0 -ldflags "-s -w -X main.version=v0.2.0"`) -> `qwenban v0.2.0`.
  - Both workflows parsed as YAML with PyYAML (`YAML OK`, jobs `test` / `release`); `actionlint` is not installed here, so it was not run.
  - Version: no `v*` tags exist, so the manifest version `0.2.0` (main.go) is newer than any release and the CHANGELOG `[0.2.0]` section stands. **Suggested tag: `v0.2.0`** (a human pushes it; this session created no tag).
  - Docs: TRY-IT now cites the second play evidence (`1220-0125-…`, `03-after-hint.txt`, `15-after-hint-after-move.txt`, `17-unsolv-hint.txt`), gives exact curl/python creation of `hard-0.xsb` and `big.sok`, uses a fresh `XDG_DATA_HOME` in the progress step, and ends with how to quit (step 20); README hint example corrected to the real level-1 hint `hint: push the box at row 8, column 6 up` and the first-build `golang.org/x/term` download noted; ARCHITECTURE `Rows()` no longer claims 10 rows. Re-run for this guide: `solve hard-0.xsb` -> `UUddLLrruuLrddlluUruuruulDDrDDllddrrUUUUluurDldDrdddlluuRuuurD` exit 0; `play two.xsb`, `type "d"`, `h` -> `hint: push the box at row 3, column 3 down`, screen byte-identical to ux evidence `15-after-hint-after-move.txt`; progress with fresh `XDG_DATA_HOME` -> relaunch `> Level 1 ✓ best 1 moves` (7 + 5 steps passed).
  - Fresh clone, following the committed README alone (`git clone . /tmp/opencode/qwenban-fresh.NnOpz8`, HEAD `64d7587`), real output:
    ```text
    --- git log -1 ---
    64d7587 Release prep 0.2.0: TRY-IT steps from latest play evidence, exact hard/big level creation, real hint example
    --- go build -o qwenban . ---
    build exit=0
    -rwxrwxr-x 1 openloop openloop 4631310 Dec 20 01:30 qwenban
    --- ./qwenban --version ---
    qwenban 0.2.0
    version exit=0
    --- ./qwenban --headless --level 1 --moves "" ---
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
    headless exit=0
    --- ./verify.sh ---
    verify: go version go1.27.0 linux/amd64
    verify: gofmt clean
    verify: go build -o /tmp/opencode/qwenban-verify.VmRDrF/qwenban .
    verify: go vet ./...
    verify: go test ./...
    ok  	github.com/openloop/qwenban	0.007s
    ok  	github.com/openloop/qwenban/internal/game	0.003s
    ok  	github.com/openloop/qwenban/internal/levelfile	0.008s
    ok  	github.com/openloop/qwenban/internal/levels	0.004s
    ok  	github.com/openloop/qwenban/internal/progress	0.002s
    ok  	github.com/openloop/qwenban/internal/solver	0.002s
    ?   	github.com/openloop/qwenban/internal/tui	[no test files]
    verify: OK
    verify exit=0
    ```
    Interactive startup from that fresh clone with `openloop play` (bare, Down, Enter, `q`) -> `play: 8 steps passed`.
