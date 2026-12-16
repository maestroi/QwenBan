<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo tools: qwenban (Go Sokoban TUI)

State as of bootstrap: goal docs only (GOAL.md, REFERENCES.md) — no `go.mod`, no `.go` files yet. The first increment creates the module (`go mod init qwenban`); every Go command below needs `go.mod` to exist.

- Language/toolchain: Go, stdlib only plus `golang.org/x/term` if needed (GOAL.md constraint). Installed: go1.27.0 linux/amd64 at `/usr/local/go/bin/go`; `GOTOOLCHAIN=auto`, so a `go 1.27.x` directive in go.mod resolves to the installed toolchain.
- Build: `go build -o qwenban .` at the repo root (GOAL.md's command). verify.sh uses `go build ./...` instead, which compiles without writing a binary into the tree.
- Tests: `go test ./...` (stdlib `testing`; no test files yet).
- Lint/format: `go vet ./...`, and `gofmt -l .` must print nothing. CI (GOAL.md "Done means") runs exactly: go build, go vet, go test ./..., gofmt -l empty.
- Dependencies: `GOPROXY=https://proxy.golang.org,direct`, `GOPATH=/home/openloop/go`. `golang.org/x/term` is already in the local module cache (v0.30.0, v0.36.0, v0.49.0) plus `golang.org/x/sys`, so requiring a cached version builds offline; `go mod tidy` may still hit the network for anything not cached.
- Gotchas:
  - `.gitignore` does NOT ignore the `qwenban` binary, and GOAL.md forbids committing build output — build into /tmp, or extend .gitignore when the module is created.
  - The TUI (level list, arrow keys, alternate screen) can't be exercised by `go test`; scripted checks belong in the plan's items via the `--headless` mode and `openloop play`, never in verify.sh.
  - Levels: embed the first 100 puzzles of the pinned Boxoban `unfiltered/test/000.txt` (REFERENCES.md URL) — e.g. download once into the repo and `go:embed`; the file is Apache-2.0, its LICENSE must ship next to the levels and be named in the README.
  - verify.sh exits 0 while the repo contains no `.go` files (nothing to build yet); from the first code increment on it runs gofmt/vet/build/test and exits non-zero on any failure.
