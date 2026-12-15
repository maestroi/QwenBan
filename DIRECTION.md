# DIRECTION — qwenban 0.2.0

**Focus:** M3 — empty / not-wall-closed / box≠goal files each give a one-line error naming file and level, exit 1, never panic; proof `sh checks/m3.sh` exits 0 (today: `M3 FAIL: solve empty.xsb error does not name the level`). The `[ux] First use` play above it is runnable now (M1/M2 green); M3 is the next code work, then M6's `--headless --file` replay (`unknown flag: --file` today).

**Parked:** hints (M7), play files (M8), progress (M9), CI/release/docs; no new fix:/re-verify:/[ux] items while the five unchecked [ux] items stand; no touching PR #1/#2 (a person merges); ragged-row input has no owner yet — not a side quest.

**Watch:** checks/m7–m9.sh never ran until now and all three call `openloop --size` without m1.sh's `play` subcommand (`usage: openloop <repo-dir>` regardless of feature state) — each milestone session fixes its own script; the [checks] gate `! sh checks/m1.sh` is now expired (m1 green), its red is by design, not a regression. M4/M5 went green as a side effect of M2's solver — recorded, not drift.

**Rulings:**
- `sh verify.sh` passing with "verify: no Go sources yet" is a bootstrap no-op, not evidence the game works; no milestone may close on it.
- The committed root `qwenban` binary violates GOAL.md's "never commit build output or binaries": M1 untracks it (`git rm --cached qwenban`) and adds it to .gitignore; verify.sh's temp-dir build is the pattern.
- REFERENCES.md's `http://www.sokobano.de/...` wiki URL is skipped by the loop's fetcher (https-only); kept as a human pointer — GOAL.md and ACCEPTANCE.md specify the level format fully, and the three raw githubusercontent Boxoban URLs (verified reachable 2026-12-15) are the real test data.
- The [checks] item's check was strengthened to `ls checks/m1.sh … && ! sh checks/m1.sh`: the scripts must exist AND actually fail before their milestone, so a scaffold that only echoes OK cannot close it.
- [devops] CI/release pipeline moved below the MVP work (next to M10): MVP-first — M2's solve path is the thinnest end-to-end product path and CI plumbing blocks nothing on it.
- The boxoban-inputs check's `curl: (23) Failure writing output` is `head -2` closing the pipe, not a fetch failure: the check passes (rc 0, `; 0` / `##########` headers seen); no fix item for it.
- M4/M5 marked `[x]` 2026-12-15 on lead-run evidence (`sh checks/m4.sh` → `M4 OK`, `sh checks/m5.sh` → `M5 OK`: first ten of each set, exit 0 within 30s, lurd letters); M4a merged into M4 — its `grep -q .`-only check was weak and fully subsumed by m4.sh on the same puzzles.
- The [checks] claim "exits 0 exactly when its milestone is met" is false for m7–m9 (missing `play` subcommand); no re-verify item added (the one-new-fix cap, [ux] items unchecked) — the bug lives inside each milestone's own check script, so M7/M8/M9 fix their script as part of closing; recorded in the PLAN header.
- Ragged rows (GOAL.md: "Rows may differ in length") give a false `no solution` on solvable levels (M2 QA note) — real gap, no item owns it; it becomes the first `fix:` item once the unchecked [ux] items clear.
