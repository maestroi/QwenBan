# CI and release workflows

- **verified** (local runs of the workflow steps, Go 1.27 on linux/amd64): `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=v0.1.0" -o qwenban-linux-amd64 .` followed by `./qwenban-linux-amd64 --version` prints `qwenban v0.1.0`. (our build)
- **verified** (local awk run against `CHANGELOG.md`, tag `v0.1.0`): the release workflow's CHANGELOG extractor selects the 30-line `## [0.1.0] - 2026-12-20` section with its `### Added` bullets; tag `v9.9.9` (no section) emits a 0-byte file, so the step's grep guard fails. (our workflow logic)
- **verified** (local runs): `--headless --level 1 --moves uuuudddruuuurdrulullldr` ends with `solved`; levels 2 and 100 with empty moves end with `not solved`; an invalid move gives `qwenban: invalid move "x": moves are l, u, r or d` on one line, exit 1. (our build)
