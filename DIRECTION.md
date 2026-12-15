# DIRECTION — qwenban 0.2.0

**Focus:** the two top items in order — [checks] writes checks/m1.sh…m10.sh (each failing until its milestone), then M1 merges the v0.1.0 source from `openloop/bench-2026-12-15-1500` (confirmed present locally and on origin) and untracks the committed `qwenban` binary; proof: `sh checks/m1.sh` exits 0 and `sh verify.sh` prints `verify: OK` on a real build.

**Parked:** M2–M11 (solve, errors, Boxoban sets, replay, hints, play files, progress, release) — nothing on this branch builds yet, so there is nothing to extend; do not reimplement the game here from scratch, do not touch or merge PR #1 (a person merges), no conformance polish (M10 stays last).

**Watch:** `sh verify.sh` is a bootstrap no-op today ("no Go sources yet") — its exit 0 proves nothing until M1 lands sources; the tracked root `qwenban` binary contradicts GOAL.md ("never commit build output or binaries") and dirties the tree on every rebuild — M1 must `git rm --cached` it and .gitignore it.

**Rulings:**
- The v0.1.0 game exists only on `openloop/bench-2026-12-15-1500` (local + origin, PR #1 open, not merged); M1's merge is the first real work — this branch has no Go sources and nothing builds today.
- `sh verify.sh` passing with "verify: no Go sources yet" is a bootstrap no-op, not evidence the game works; no milestone may close on it.
- The committed root `qwenban` binary violates GOAL.md's "never commit build output or binaries": M1 untracks it (`git rm --cached qwenban`) and adds it to .gitignore; verify.sh's temp-dir build is the pattern.
- REFERENCES.md's `http://www.sokobano.de/...` wiki URL is skipped by the loop's fetcher (https-only); kept as a human pointer — GOAL.md and ACCEPTANCE.md specify the level format fully, and the three raw githubusercontent Boxoban URLs (verified reachable 2026-12-15) are the real test data.
- The [checks] item's check was strengthened to `ls checks/m1.sh … && ! sh checks/m1.sh`: the scripts must exist AND actually fail before their milestone, so a scaffold that only echoes OK cannot close it.
