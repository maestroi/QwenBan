# CHECKS — qwenban

Ground-truth checks, one bullet each; exit 0 = pass. Milestone tag in parentheses = the plan item the check proves.

- **verify** (M1): `./verify.sh` — repo gate (gofmt/vet/build/test); exit 0 = all four pass. Was a trivial "no Go sources yet" pass while the repo was docs-only (recorded weak); since M1 it runs the real gate — seen green 2026-12-15. It proves the code compiles and tests pass, not that any milestone works.
- **m1-version** (M1): `go test -run TestVersionMatchesVersionFile ./...` — `--version` output must equal `qwenban $(cat VERSION)` (VERSION file is the external reference, not the code's own output); seen to FAIL when main.go printed 9.9.9 instead.
- **m1** (M1): `sh checks/m1.sh` — the real binary: `--version` prints `qwenban 0.1.0`; `--level 0`, `--level 101` and `--bogus` each print one error line and exit 1, no panic; seen green 2026-12-15.
- **boxoban-000-ref** (M3): `curl -sf https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt | head -12` — pinned file fetches and puzzle 0 matches ACCEPTANCE.md's recorded rows (`##########` / `###    . #` / `## .   $.#`, `@` on puzzle row 9, `$` directly above; 1000 puzzles in file). Partial: the full M3 row-for-row diff of all 100 levels cannot run until levels are embedded.
