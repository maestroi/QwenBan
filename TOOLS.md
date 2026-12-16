<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo tooling (added by the loop)

- **Language / stack**: Go, per GOAL.md — standard library only, plus `golang.org/x/term` if needed for raw terminal mode. Go 1.27 required; installed: `go1.27.0 linux/amd64` at `/usr/local/go/bin/go`.
- **Build system**: Go modules. The repo is currently empty (no `go.mod`, no sources yet); the first increment creates the module (`go mod init`) and builds with `go build -o qwenban .` at the repo root.
- **Test runner**: `go test ./...` (stdlib `testing`). No test files exist yet; the command exits 0 with "no test files" until they appear.
- **Linter / formatter**: `go vet ./...` and `gofmt -l .` (must be empty, per GOAL.md "Done means"). Both are cheap and run in `verify.sh`.
- **Gate**: `./verify.sh` — runs build + vet + test + gofmt check; exits non-zero on any failure. It deliberately contains only the repo's own checks; GOAL.md acceptance checks (headless play, level correctness, terminal behaviour) belong to the plan items, not the gate.
- **Dependencies**: `golang.org/x/term` is already in the local module cache (`~/go/pkg/mod`) and `proxy.golang.org` is reachable (HTTP 200), so `go get golang.org/x/term` should work offline-ish. `GOPATH=/home/openloop/go`.
- **Gotchas**:
  - Until `go.mod` exists there is nothing to build; `verify.sh` passes trivially in that state and starts checking for real as soon as the module appears.
  - Never commit the `qwenban` binary or other build output (GOAL.md constraint); `verify.sh` only runs `go build ./...`, which writes no binary into the tree. If an increment produces a binary at the repo root, add it to `.gitignore`.
  - GOAL.md pins the Boxoban source file and commit (REFERENCES.md); level data work must download from that pinned URL, not a moving master branch.
