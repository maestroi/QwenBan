<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo tooling notes (Go / qwenban)

- Language: Go 1.27 (installed: go1.27.0 linux/amd64 at /usr/local/go/bin/go).
- Build: `go build -o qwenban .` at repo root (per GOAL.md). Never commit the binary; add `qwenban` to .gitignore if not already.
- Tests: `go test ./...` (stdlib testing; no test files yet — add `_test.go` files as features land).
- Lint/vet: `go vet ./...`; formatting: `gofmt -l .` must print nothing (GOAL.md CI gate). No golangci-lint configured.
- Deps: standard library only, plus `golang.org/x/term` allowed. If added, `go mod tidy` must run with network; module path not yet chosen.
- Gotchas:
  - Terminal UI needs a TTY; keep game logic headless-testable (plain functions) so `go test` covers rules without a terminal.
  - Boxoban levels must be built into the binary (embed) — no runtime downloads in tests.
  - GOFLAGS/proxy: if `golang.org/x/term` is fetched, GOPROXY must be reachable; check `go env GOPROXY` on first use.
- verify.sh is the gate: gofmt, go vet, go build, go test ./... (and it passes trivially while the repo is still empty — no go.mod yet).
