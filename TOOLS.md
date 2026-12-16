<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo toolchain (qwenban: Go Sokoban)

- Language/toolchain: Go. `go version` -> go1.27.0 linux/amd64 at `/usr/local/go/bin/go` (matches the GOAL.md "Go 1.27" constraint). `gofmt` sits next to it. `GOTOOLCHAIN=auto`, so a `go.mod` toolchain line upgrades itself if ever needed.
- Build (the repo's own command, per GOAL.md): `go build -o qwenban .` at the repo root. Never commit the binary (GOAL.md constraint; `.gitignore` does not list `qwenban` yet — build elsewhere or delete it).
- Vet: `go vet ./...` (GOAL.md "Done means" includes it in CI).
- Tests: `go test ./...` (repo's own suite; prints `[no test files]` and exits 0 until tests exist).
- Lint/format: no golangci-lint; the CI gate is `gofmt -l` printing nothing. Run `gofmt -w .` to fix.
- Deps: standard library only, plus `golang.org/x/term` if needed (GOAL.md). Proxy reachable (`https://proxy.golang.org`, HTTP 200) and the module cache already holds `golang.org/x/term` (v0.30.0/v0.36.0/v0.49.0) and `golang.org/x/sys`, so offline builds of those work.
- Gate: `./verify.sh` (sh, `set -e`) runs gofmt check, `go vet ./...`, root build into a temp dir, and `go test ./...`; exits non-zero on any failure. While the tree has no `.go` files it prints a notice and exits 0 — from the first increment with code on, the checks run for real. It contains no acceptance checks (headless play, level compares) — those belong to plan items.
- Gotchas: no Makefile/CI config yet (GOAL.md wants GitHub Actions later); levels come from the pinned Boxoban file in REFERENCES.md (network fetch when generating level data — do it once, then embed); raw-terminal TUI work is testable via `openloop play`, but keep `go test` headless-only so verify.sh never needs a pty.
