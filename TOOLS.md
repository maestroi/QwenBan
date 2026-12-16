<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo tools: qwenban (Go Sokoban TUI)

- Stack: Go, standard library only, plus `golang.org/x/term` if raw terminal mode needs it (GOAL.md constraint). Toolchain here: `go1.27.0 linux/amd64` at `/usr/local/go/bin/go`; GOAL pins Go 1.27 — matches.
- Module: no `go.mod` yet; the first code increment must `go mod init qwenban` (repo root). `golang.org/x/term` is in the module cache (`/home/openloop/go/pkg/mod/golang.org/x/term@v0.49.0` etc.) and proxy.golang.org is reachable, so `go get golang.org/x/term` works.
- Build: `go build -o qwenban .` at the repo root (GOAL.md constraint). Never commit the binary — `.gitignore` does not list `qwenban` yet; add it when the first binary lands.
- Checks: `go vet ./...` (linter), `go test ./...` (tests, stdlib `testing`), `gofmt -l .` must print nothing (formatter). CI in GOAL.md mirrors exactly these.
- Gate: `./verify.sh` (POSIX sh, `set -eu`) runs build + vet + test + gofmt; while the repo has no `.go` files it reports "nothing to check" and passes, so the first increment is not born failing.
- Gotchas: it is a TUI — anything needing a real terminal can be driven with `openloop play` (block above); logic should be tested via the goal's headless mode (`--headless --level N --moves ...`), no TTY required. Levels are Boxoban puzzles 0–99 from the pinned URL in REFERENCES.md (needs network to fetch once; ship LICENSE next to them). Exit codes matter: bad flag/level/move = one-line error + exit 1, never a panic.
