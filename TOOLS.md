<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## This repo: qwenban (Sokoban in Go)

State: brand-new repo — GOAL.md, REFERENCES.md, .gitignore only. No `go.mod` and no
`.go` files yet; the first increment must add them (`go mod init qwenban`).

- Language/toolchain: Go. Installed: `go1.27.0 linux/amd64` (goal pins Go 1.27;
  `GOTOOLCHAIN=auto`, so a `go` directive above 1.27 would try to download a toolchain).
- Build: `go build -o qwenban .` at the repo root (goal constraint). Never commit the
  binary; `verify.sh` deletes it after building, and `/qwenban` is in .gitignore.
- Test runner: `go test ./...` (stdlib `testing` only; no test files yet).
- Lint/format: `go vet ./...` and `gofmt -l .` (the latter must print nothing).
  Goal's CI list is exactly: `go build`, `go vet`, `go test ./...`, empty `gofmt -l`.
- Dependencies: standard library only, plus `golang.org/x/term` for raw terminal mode
  if needed. `GOPROXY=https://proxy.golang.org,direct`; x/term is already in the local
  module cache (`/home/openloop/go/pkg/mod/golang.org/x/term@v0.30.0, v0.36.0, v0.49.0`,
  with x/sys), so `go mod tidy` can work offline; prefer the cached versions if the
  network is unavailable.
- Gate: `./verify.sh` — runs gofmt, vet, build, tests. It deliberately does NOT run
  goal acceptance checks (headless runs, level fidelity vs Boxoban, TUI via
  `openloop play`); those belong to the plan items. For TUI-level checks later, use
  `openloop play` from the block above (no tmux hand-rolling).
- Gotchas:
  - `gofmt -l .` exit code is 0 even when files need formatting — compare output, not exit status.
  - `go build ./...` with a single main package would drop a `qwenban` binary in the
    tree; verify.sh uses the goal's exact `-o qwenban .` form and removes it.
  - Level data (first 100 puzzles of Boxoban `unfiltered/test/000.txt`, pinned commit
    in REFERENCES.md) must be built into the binary; the raw file is fetched from the
    pinned URL when the levels increment is done, and its LICENSE must ship next to it.
