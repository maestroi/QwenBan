<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo facts: qwenban (Go Sokoban, per GOAL.md)

- **Language / toolchain:** Go. Installed: `go1.27.0 linux/amd64` at `/usr/local/go/bin/go` (gofmt alongside). GOAL pins Go 1.27 — matches. GOMODCACHE `/home/openloop/go/pkg/mod`, GOPROXY `https://proxy.golang.org,direct`.
- **Build:** GOAL's command is `go build -o qwenban .` at the repo root (main package at root). `./verify.sh` uses `go build -o <tmp>/qwenban .` plus `go build ./...` (compiles everything, no binary left in the tree — .gitignore/GOAL: never commit build output).
- **Tests:** `go test ./...` (stdlib `testing`). No test files yet → prints "no test files", exits 0. Results are cached; use `-count=1` to force a rerun.
- **Vet:** `go vet ./...` (part of GOAL's "Done means" CI list).
- **Formatter/linter:** `gofmt` only (no golangci-lint etc. here). Gate: `gofmt -l .` output must be empty — note `gofmt -l` exits 0 even when it lists files, so verify.sh treats non-empty output as failure.
- **Dependencies:** stdlib only, plus `golang.org/x/term` if needed (GOAL constraint). x/term is not vendored/cached yet; fetching it needs the proxy (network). Prefer stdlib unless raw terminal mode forces x/term.
- **Gate:** `./verify.sh` (sh, `set -e`): build → vet → test → gofmt; exits non-zero on any failure. It runs only the repo's own checks — never GOAL.md acceptance checks (headless play, level data, terminal behaviour), which belong to the plan's check items.
- **Current state gotcha:** the tree has no Go code yet (only markdown). verify.sh exits 0 vacuously while `go.mod` is absent and becomes the real gate as soon as `go.mod` exists.
- **Stale files gotcha:** working-tree `PLAN.md` and `DIRECTION.md` (untracked) describe a previous run's tree (Goal 2, `checks/g2m*.sh`, CHANGELOG 0.2.0) with files and commits that do not exist here — do not trust them; GOAL.md + REFERENCES.md are authoritative.
