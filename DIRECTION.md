# DIRECTION — qwenban 0.2.0

**Focus:** M2 — wire `qwenban solve FILE` end to end (main.go dispatch → xsb.go parse → solver.go search) so the MVP runs: proof `sh checks/m2.sh` exits 0 (`./qwenban solve t.xsb` prints `R`, exit 0). Then M3 errors, then the Boxoban ladder M4a/M4/M5.

**Parked:** hints (M7), play files (M8), progress (M9), CI/release/docs ([devops], M10, M11) — all depend on the solver and parser that do not exist yet; do not start them before M2 lands. No new fix:/re-verify:/[ux] items while the three unchecked [ux] items stand. No touching PR #1/#2 (a person merges).

**Watch:** healthy ladder — verify.sh and m1 green on real output; m2/m3 red exactly as designed (`unknown flag: solve`). Plan drift found and fixed: M5 (hard set) had no item despite GOAL success #2 requiring both sets, and [devops] CI sat above the MVP. The boxoban-inputs check prints `curl: (23)` noise because `head -2` closes the pipe — it passes (rc 0, correct headers), do not mistake it for a failure.

**Rulings:**
- The v0.1.0 game exists only on `openloop/bench-2026-12-15-1500` (local + origin, PR #1 open, not merged); M1's merge is the first real work — this branch has no Go sources and nothing builds today.
- `sh verify.sh` passing with "verify: no Go sources yet" is a bootstrap no-op, not evidence the game works; no milestone may close on it.
- The committed root `qwenban` binary violates GOAL.md's "never commit build output or binaries": M1 untracks it (`git rm --cached qwenban`) and adds it to .gitignore; verify.sh's temp-dir build is the pattern.
- REFERENCES.md's `http://www.sokobano.de/...` wiki URL is skipped by the loop's fetcher (https-only); kept as a human pointer — GOAL.md and ACCEPTANCE.md specify the level format fully, and the three raw githubusercontent Boxoban URLs (verified reachable 2026-12-15) are the real test data.
- The [checks] item's check was strengthened to `ls checks/m1.sh … && ! sh checks/m1.sh`: the scripts must exist AND actually fail before their milestone, so a scaffold that only echoes OK cannot close it.
- M5 (first ten hard puzzles in seconds) had no plan item although the header promises M1–M10 and GOAL success #2 requires both sets: added as a milestone item between M4 and [ux] Real puzzles, check `sh checks/m5.sh`.
- [devops] CI/release pipeline moved below the MVP work (next to M10): MVP-first — M2's solve path is the thinnest end-to-end product path and CI plumbing blocks nothing on it.
- The boxoban-inputs check's `curl: (23) Failure writing output` is `head -2` closing the pipe, not a fetch failure: the check passes (rc 0, `; 0` / `##########` headers seen); no fix item for it.
