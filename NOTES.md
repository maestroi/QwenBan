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
