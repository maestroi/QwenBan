<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo facts (written by the loop)

- Language: Go. `go version`: go1.27.0 linux/amd64. Build: `go build -o qwenban .` at repo root (GOAL.md constraint). Standard library only, plus `golang.org/x/term` if needed.
- Currently NO go.mod and no .go files exist yet; the first increment must create them (module e.g. `qwenban`). verify.sh skips Go checks until .go files exist.
- Tests: `go test ./...` (stdlib testing, no runner config). Lint/format: `gofmt -l .` must be empty; `go vet ./...`.
- Gotchas: never commit the `qwenban` binary or build output (.gitignore). Boxoban level data must come from the pinned commit in REFERENCES.md (Apache-2.0; ship LICENSE next to levels). Headless mode (`--headless --level N --moves luLR`) is part of the game, so it is testable via `go test`. Terminal UI checks use `openloop play` (see block above).
- verify.sh = repo's own checks only (build, vet, gofmt, go test). Goal acceptance checks (headless pass messages, reference compares) live in the plan items, NOT in verify.sh.
