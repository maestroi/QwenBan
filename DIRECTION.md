# DIRECTION — qwenban

**Focus:** Close the stale-red CI (the `regression [ci]` item): push the branch's 8 unpushed commits — M2's headless play, green locally — so CI finally runs against real code and the "Headless outcome on a few levels" step goes green. Proven by `/home/openloop/.local/bin/openloop ci` exiting 0. Every red run on GitHub is against a pre-M2 commit (the failed log shows the M1-era stub "headless play is not implemented yet"); no code change is expected, and the workflow step must never be weakened.

**Parked:** M4–M8 TUI work and release/packaging — no screen work until the branch's CI is green and M3's 100-level diff (`sh checks/m3.sh`) passes; building on unpushed code or unverified level data repeats the stale-red pattern.

**Watch:** The loop reported "CI is red" in two sessions while M1/M2 went green — both reds are pre-M2 commits and the branch has not been pushed since 15:28; until the push happens, every session will see this red, so resolve it once by pushing instead of chasing it as a code defect. Also: m6.sh/m7.sh gate on a recorded `SOLUTION` — M6 now owns the derivation (plan text adjusted), M7 reuses it.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- The branch's red CI is stale, not a defect: every GitHub run is against a pre-M2 commit (`.git/openloop-ci-failed.log` shows the M1-era stub message) and the branch is 8 commits ahead of origin, so CI has never tested M2's code. The `regression [ci]` item's job is to push and confirm green — do not change working code (`sh checks/m2.sh` passes today) and never weaken the workflow step.
- M2's `- [x]` stands: `sh checks/m2.sh` passes today against a freshly fetched pinned reference; no re-verify item needed.
- M3's `TestLevelsMatchPinnedFile` must pass with `QWENBAN_LEVELS_FILE` unset (CI runs `go test ./...`) — default to the embedded `levels/000.txt`; m3.sh overrides with a fresh download. "Never skip" binds m3.sh runs only.
- M6 records the level-1 solution in `checks/m6.sh`; M7 reuses it if M6 landed first — solution derivation is not a separate item.
- Dropped prior rulings as no longer applying: verify.sh's "no Go sources yet" trivial pass (a real gate since M1), the M10 relabel (no M10 in the plan), and the old regression-duplicate merge (that item is gone; the new one is governed by the stale-red ruling above).
