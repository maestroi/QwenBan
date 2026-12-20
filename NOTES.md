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
