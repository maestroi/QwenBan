# DIRECTION — qwenban

**Focus:** M8 — direct start and resize: `--level 42` must open level 42's board immediately (today m8.sh fails on the level-list screen — `--level N` only selects N in the list; direct start is M8's job per the M4 QA note), and a terminal resize must redraw the board in place. Proven by `sh checks/m8.sh` exiting 0.

**Parked:** M9, the [devops] release-prep item and the release/ux plays until M8 and [ux] Full game land — m9.sh passes today, but its tag/release half is a human's push and early release work only distracts from the last feature. Never touch or weaken the CI workflow (green per `gh run list`, re-confirmed by m9.sh today). The open `[ux]` plays are human plays with no command check — they must not be turned into fix items.

**Watch:** Every ground-truth check is green except m8, which is open work, not a regression — no repeat-failure pattern to attack. The sessions' hand `qb`/`openloop play`/`python3` calls are QA driving the TUI; keep using checks/m*.sh and `openloop play` itself (no new tools/ item — the scripts already do the job). A stray `qwenban` binary sits at the repo root (gitignored, uncommitted); build with `-o` outside the repo per TOOLS.md.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- M2's `- [x]` stands: `sh checks/m2.sh` passes today against a freshly fetched pinned reference; no re-verify item needed.
- M3's `TestLevelsMatchPinnedFile` must pass with `QWENBAN_LEVELS_FILE` unset (CI runs `go test ./...`) — default to the embedded `levels/000.txt`; m3.sh overrides with a fresh download. "Never skip" binds m3.sh runs only.
- CI is green on the pushed branch (`openloop ci` exit 0 at 15:51, regression item closed and archived): the old stale-red ruling no longer applies; never weaken or skip the workflow's headless step.
- `openloop ci` prints "ci: green (no CI to judge)" with a push WARN: the sandbox cannot push to origin (access rights) — pushes are the loop's job, never a session's; do not treat the WARN as a defect.
- m8.sh fails today on the list screen for `--level 42` (direct start unimplemented): the open M8 item owns it — no new fix item, since an equivalent unchecked line already exists.
- m9.sh passes today (CI green on branch, `--version` 0.1.0, LICENSE/README/CHANGELOG present): M9 stays open only for the human-pushed tag/release; its README keyword-grep weakness stays owned by the [devops]/[ux] items, no strengthening item.
- No tools/ item: the repeated hand jobs are QA playing the TUI via the loop's own `openloop play` and the checks/m*.sh scripts; a new tool would duplicate them.
