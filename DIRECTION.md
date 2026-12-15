# DIRECTION — qwenban

**Focus:** M2, the walking skeleton: wire levels.go (embed the pinned 000.txt, parse the "; N" headers), game.go (move/push/blocked/undo/restart/solved/counters) and headless.go (l u r d in either case, board rows then `solved`/`not solved`) so `go build -o /tmp/qb .` yields a binary that plays headless end to end. Proven by `sh checks/m2.sh` — fails today with `M2 FAIL: --moves d exit 1, want 0` (headless is still a stub); the red CI "Headless outcome" step goes green with the same work.
**Parked:** M3–M9 and the release/ux items — M3 needs M2's embedded levels, the TUI (M4–M8) and packaging need a binary that actually plays; no screen work until m2.sh passes.
**Watch:** CI red is a symptom of the stubbed headless path, not an independent defect — the duplicate `regression [ci]` item was merged into M2; do not split CI work into its own fix again. LESSONS' standing risk (green unit checks, red end-to-end) holds: keep m2.sh, not verify.sh, as the first end-to-end proof.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- verify.sh's "no Go sources yet" exit 0 is a trivial pass, recorded as weak in CHECKS.md; it proves no milestone until Go code exists.
- The `regression [ci]` item was a duplicate of M2 (CI's headless step fails only while headless play is stubbed; its recorded "cannot find main module" cause was M1's missing go.mod, already fixed): merged into M2, whose clause forbids weakening the workflow; CI green is re-proven under M9.
- M10 relabelled to a plain `[ux]` item: ACCEPTANCE.md defines M1–M9 only, and the release play stays after M9.
- Dropped the prior "no plan changes this run" ruling: its premise (every runnable check passes) is false now — m2.sh and m3.sh fail until M2/M3 land.
