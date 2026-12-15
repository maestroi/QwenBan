# DIRECTION — qwenban

**Focus:** Ship the walking skeleton: land the checks/ scripts ([checks] item), then M1 and M2 so `go build -o /tmp/qb .` yields a binary that runs `--headless --level 1 --moves u` end to end — board rows with the pushed box, last line `not solved`, exit 0. Proven by `sh checks/m2.sh`.
**Parked:** Everything screen-side (M4–M8), solve flow (M7) and packaging/release (M9, release prep) — none of it can build on a binary that does not exist yet.
**Watch:** Repo is docs-only, so no failure pattern yet; the standing risk (LESSONS.md) is green unit checks with the end-to-end path still red — keep M2 as the first real end-to-end proof.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- verify.sh's "no Go sources yet" exit 0 is a trivial pass, recorded as weak in CHECKS.md; it proves no milestone until Go code exists.
- No plan changes this run: every check that can run today passes, and the plan's M1–M2 order already ships the walking skeleton before any TUI work.
