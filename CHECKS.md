# CHECKS — qwenban 0.2.0

Ground-truth checks that pass right now (2026-12-15, after M1 merged the v0.1.0
sources from `openloop/bench-2026-12-15-1500`). Exit 0 = pass.

- **verify-gate** (M1): `sh verify.sh` — prints `verify: OK`; now the real gate
  (gofmt, go vet, build-to-temp, go test ./...) since the Go sources are on this branch.
- **m1** (M1): `sh checks/m1.sh` — the full milestone check: go build, verify: OK,
  `--version` prints `qwenban <semver>`, the root `qwenban` binary is untracked, and
  the TUI lists the numbered built-in levels and plays one (move, undo, restart, quit).
  Seen failing before the merge (`M1 FAIL: go build`).
- **boxoban-inputs** (M4, M5): `sh -c 'for f in README.md unfiltered/test/000.txt hard/000.txt; do curl -fsS https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/$f | head -2 || exit 1; done'` — the pinned Boxoban files are reachable and in the right format ("# Boxoban" README, `; 0` headers, `##########` wall rows).
- **solve-wiki** (M2): `go test -run 'TestSolve|TestParseLevels' .` — the M2 unit tests: the Wiki example parses to one trimmed level, `Solve` returns the documented push `R` (ACCEPTANCE.md M2, hand-derived there), the CLI path prints it with exit 0, and a corner-frozen box reports no solution. Seen red on the pre-implementation stubs (`ok=false` / not-implemented errors).

Note: the pre-M1 `committed-binary` check (`./qwenban --version` on the tracked root
binary) is gone — M1 untracked that binary (GOAL.md: never commit binaries); the
version is now proven by the fresh build inside checks/m1.sh instead.
