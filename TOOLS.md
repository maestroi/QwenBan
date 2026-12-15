<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Toolchain

- **Go 1.27.0** at `/usr/local/go/bin/go` (plus `gofmt`) — matches GOAL.md's "Go 1.27" constraint. Confirm with `go version`.
- Standard library only, plus `golang.org/x/term` if the TUI needs raw mode (first `go get` needs network/GOPROXY).
- Test runner: `go test`. Lint/format: `gofmt` (no golangci-lint installed).

## Commands

- Build: `go build -o qwenban .` at the repo root (per GOAL.md). **Caution:** a bare `go build` / `go build ./...` also drops the `qwenban` binary into the repo root and `.gitignore` does not cover it — always pass `-o` outside the repo when checking from scripts (verify.sh does).
- Vet: `go vet ./...`
- Test: `go test ./...`
- Format check: `gofmt -l .` — must print nothing; any listed file is unformatted.
- Run: `./qwenban` (TUI); headless: `./qwenban --headless --level N --moves <lu...>` per GOAL.md item 3.

## Gotchas

- The repo currently contains **no Go code** (docs only, no `go.mod`); verify.sh detects that and exits 0 with a note until the first increment adds sources.
- In a module with zero packages, `go vet ./...` and `go test ./...` exit 1 ("matched no packages") — do not run them before code exists.
- GOAL.md's "Done means" acceptance checks (headless solved output, level N vs the pinned Boxoban file, terminal restore) belong to the plan's own checks and `openloop gate`, never to verify.sh.
- Levels come from the pinned Boxoban URL in REFERENCES.md (Apache-2.0); no level file is in the repo yet.
