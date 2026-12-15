# DIRECTION — qwenban

**Focus:** [ux] Full game — the blind human play of the whole loop (list → level → arrows/WASD → push → solved line → Enter next → u/r mid-level → --level start → resize while playing → q). The play is the check; no command proves it. Meanwhile every command check stays green (verify + m1–m9 + devops grep all pass today).

**Parked:** M9's tag/release half, the [devops] release-prep item and the [ux] Release play until [ux] Full game lands — m9.sh passes today but the v0.1.0 tag push is a human's, and early release work only distracts from the last feature. Never touch or weaken the CI workflow (green per `gh run list`, re-confirmed by m9.sh today). The open `[ux]` plays are human plays with no command check — they must not be turned into fix items.

**Watch:** No failure pattern — all eleven ground-truth checks green on 2026-12-15; the only open work is human plays and the human tag push. The sessions' hand `qb`/`openloop play`/`python3` calls are QA driving the TUI; keep using checks/m*.sh and `openloop play` itself (no new tools/ item). A stray `qwenban` binary sits at the repo root (gitignored, uncommitted); build with `-o` outside the repo per TOOLS.md.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- M2's `- [x]` stands: `sh checks/m2.sh` passes today against a freshly fetched pinned reference; no re-verify item needed.
- M3's `TestLevelsMatchPinnedFile` must pass with `QWENBAN_LEVELS_FILE` unset (CI runs `go test ./...`) — default to the embedded `levels/000.txt`; m3.sh overrides with a fresh download. "Never skip" binds m3.sh runs only.
- CI is green on the pushed branch (`openloop ci` exit 0 at 15:51, regression item closed and archived): the old stale-red ruling no longer applies; never weaken or skip the workflow's headless step.
- `openloop ci` prints "ci: green (no CI to judge)" with a push WARN: the sandbox cannot push to origin (access rights) — pushes are the loop's job, never a session's; do not treat the WARN as a defect.
- m9.sh passes today (CI green on branch, `--version` 0.1.0, LICENSE/README/CHANGELOG present): M9 stays open only for the human-pushed tag/release; its README keyword-grep weakness stays owned by the [devops]/[ux] items, no strengthening item.
- No tools/ item: the repeated hand jobs are QA playing the TUI via the loop's own `openloop play` and the checks/m*.sh scripts; a new tool would duplicate them.
- M8 landed and QA-passed (m8.sh green 2026-12-15, direct start + resize verified by QA); every command check passes today, so no new fix/re-verify items — the next increment is the [ux] Full game blind play, with M9/[devops]/release-play parked behind it.
