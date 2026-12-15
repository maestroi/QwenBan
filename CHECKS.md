# CHECKS — qwenban

Ground-truth checks, one bullet each; exit 0 = pass. Milestone tag in parentheses = the plan item the check proves.

- **verify** (M1): `./verify.sh` — repo gate (gofmt/vet/build/test); exits 0 with "no Go sources yet" until the first .go file lands. Weak right now: a trivial pass that proves nothing about the program — do not count it as milestone progress; it becomes real once M1 adds code.
- **m1-version** (M1): `go test -run TestVersionMatchesVersionFile ./...` — `--version` output must equal `qwenban $(cat VERSION)` (VERSION file is the external reference, not the code's own output); seen to FAIL when main.go printed 9.9.9 instead.
- **boxoban-000-ref** (M3): `curl -sf https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt | head -12` — pinned file fetches and puzzle 0 matches ACCEPTANCE.md's recorded rows (`##########` / `###    . #` / `## .   $.#`, `@` on puzzle row 9, `$` directly above; 1000 puzzles in file). Partial: the full M3 row-for-row diff of all 100 levels cannot run until levels are embedded.
