<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Project tooling (qwenban)

_State at bootstrap (2026-12-20): the repo is greenfield — no `go.mod` and no `.go` files yet. The notes below describe what the code increments use; `verify.sh` skips the Go checks until the first `.go` file exists, so the gate passes on the empty tree._

- **Language / stack**: Go 1.27 (installed: `go1.27.0 linux/amd64` at `/usr/local/go/bin/go`, with `gofmt` alongside it), Go modules, standard library only plus `golang.org/x/term` for raw terminal mode. No Makefile and no third-party test or lint tools.
- **Layout**: module at the repo root (`go.mod`), root package `main` so `go build -o qwenban .` at the root produces the binary. Embedded level files live next to the code that embeds them (`//go:embed` patterns cannot contain `..`), with Boxoban's Apache-2.0 `LICENSE` next to the levels.
- **Build**: `go build -o qwenban .` from the repo root (the goal's command). `verify.sh` builds the root binary into a temp dir instead, so no build output is left in the tree.
- **Test runner**: `go test ./...` (standard `testing` package, `*_test.go` next to the code). Keep the repo's own tests headless/non-interactive so the gate never needs a TTY.
- **Vet**: `go vet ./...`.
- **Formatter / lint**: `gofmt -l .` — the gate fails if it prints anything; fix with `gofmt -w .`. No linter beyond `gofmt` + `go vet`.
- **Run**: `go run .` (or build `./qwenban` and run it). Interactive play needs a real terminal; reach for `/home/openloop/.local/bin/openloop play ... -- ./qwenban < SCRIPT` in acceptance checks. `--headless --level N --moves ...` works without a terminal.
- **Gate**: `./verify.sh` (executable, `/bin/sh`, `set -e`) checks format, builds every package (`go build -o <tmp>/bin/ ./...` when there are main packages, else `go build ./...`), builds the root binary as `go build -o <tmp>/qwenban .` (when the root is `package main`), runs `go vet ./...` and `go test ./...`. It contains only the repo's own checks; goal acceptance checks (headless output on real levels, TTY play, release/CI) belong to the plan's items and `openloop gate`, not here.

### Dependencies / network
- `golang.org/x/term` is the only allowed external import. The module cache already holds `v0.30.0`, `v0.36.0`, `v0.49.0` (with matching `golang.org/x/sys`). Network to `proxy.golang.org` works (HTTP 200 checked 2026-12-20), so `go get golang.org/x/term@v0.49.0` / `go mod tidy` works; commit `go.mod` and `go.sum`.
- Boxoban levels and their LICENSE are fetched once over HTTPS from the pinned `raw.githubusercontent.com` URLs in `REFERENCES.md` (reachable, HTTP 200 checked 2026-12-20), then committed/embedded so build, test and run need no network.

### Gotchas
- `verify.sh` passes on the empty repo before the first code increment: it prints a note and exits 0 when no `.go` file exists. Once any `.go` file exists it expects `go.mod` and runs the full gate.
- Never leave `qwenban` or other build output in the repo: `/qwenban` is in `.gitignore`, and `verify.sh` builds into `mktemp -d` (cleaned on exit). Note `go build ./...` writes the binary into the cwd when the pattern resolves to a single main package, even though the docs suggest otherwise; that is why `verify.sh` uses `-o <tmp>/bin/ ./...` whenever main packages exist.
- `gofmt -l .` walks the whole tree and is not a linter — use `go vet ./...` for correctness checks.
- `GOTOOLCHAIN=auto` is set: keep the `go` directive in `go.mod` at `1.27` (or `1.27.0`), matching the installed toolchain, so Go never tries to download another toolchain.
- `CGO_ENABLED=1` is the default here; don't rely on cgo — builds/tests must stay pure Go (standard library + `x/term`).
- `go test` caches results; after changing embedded level files or other non-Go inputs run `go test -count=1 ./...` yourself if you need certainty.
- `//go:embed` patterns cannot contain `..`; keep embedded level files under the package directory.
- Do not put interactive/TTY tests or goal acceptance checks in `verify.sh`.
