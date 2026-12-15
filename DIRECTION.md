# DIRECTION — qwenban 0.2.0

**Focus:** the [ux] Real puzzles play (runnable now — the play is the check), then M7 hints: its session must first fix checks/m7.sh's `openloop` invocation (add `play`, m1.sh's form) or it cannot pass — today `usage: openloop <repo-dir>` / `M7 FAIL: hint playthrough`; proof `sh checks/m7.sh` exits 0.

**Parked:** M8/M9 (same `openloop` script bug — each session fixes its own script per ruling); CI/release/docs (below MVP; note .github/workflows/ci.yml and release.yml already exist in-repo, so that item's fresh-clone check may close with one run); no new fix:/re-verify:/[ux] items while the three unchecked [ux] items stand; ragged rows waits per ruling; drive the TUI with `openloop play --size 100x40 --` (m1.sh template), never `script ./qwenban` with guessed sleeps.

**Watch:** m7–m9 failed with `usage: openloop <repo-dir>` a third run running — the invocation bug is unfixed and blocks those three milestones until each session fixes its own script; m10 red only on missing README docs; M1–M6 green and stable across three lead runs.

**Rulings:**
- `sh verify.sh` passing with "verify: no Go sources yet" is a bootstrap no-op, not evidence the game works; no milestone may close on it.
- REFERENCES.md's `http://www.sokobano.de/...` wiki URL is skipped by the loop's fetcher (https-only); kept as a human pointer — GOAL.md and ACCEPTANCE.md specify the level format fully, and the three raw githubusercontent Boxoban URLs (verified reachable 2026-12-15) are the real test data.
- [devops] CI/release pipeline moved below the MVP work (next to M10): MVP-first — M2's solve path is the thinnest end-to-end product path and CI plumbing blocks nothing on it.
- The boxoban-inputs check's `curl: (23) Failure writing output` is `head -2` closing the pipe, not a fetch failure: the check passes (rc 0, `; 0` / `##########` headers seen); no fix item for it.
- M4/M5 marked `[x]` 2026-12-15 on lead-run evidence (`sh checks/m4.sh` → `M4 OK`, `sh checks/m5.sh` → `M5 OK`: first ten of each set, exit 0 within 30s, lurd letters); M4a merged into M4 — its `grep -q .`-only check was weak and fully subsumed by m4.sh on the same puzzles.
- The [checks] claim "exits 0 exactly when its milestone is met" is false for m7–m9 (missing `play` subcommand); no re-verify item added (the one-new-fix cap, [ux] items unchecked) — the bug lives inside each milestone's own check script, so M7/M8/M9 fix their script as part of closing; recorded in the PLAN header.
- Ragged rows (GOAL.md: "Rows may differ in length") give a false `no solution` on solvable levels (M2 QA note) — real gap, no item owns it; it becomes the first `fix:` item once the unchecked [ux] items clear.
- 2026-12-15 (3rd lead): M6 green (m6.sh rc 0, archived), so the old Focus's "M7 then [ux] Real puzzles" is superseded — plan order keeps [ux] Real puzzles above M7 because its claims are already proven by M2/M4/M6 green and the play is the check. m7–m10 all red map to existing unchecked milestone items (no new items; cap also binds). m4/m5's noted weakness is now covered by M6's replay proof (CHECKS.md updated). The 2nd-lead ruling is dropped as spent (its cap and weakness points re-stated here).
