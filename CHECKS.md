# CHECKS.md — qwenban acceptance checks

Each check exits 0 exactly when its milestone holds, judged from the
product as a person sees it: the built binary (`go build -o qwenban .`),
the TUI driven with `openloop play`, tmux for the one resize a person
would drag. None needs a merge, a pushed tag or a published release.
Run them all with `openloop gate`.

- **m1** (M1): `sh checks/m1.sh`
  - hardened 2026-12-16: asserts the "out of range" text for `--level 0`/`--level 101` (a generic exit-1 once passed on a terminal ioctl, hiding the list-opening bug); the boundary bullet below is the standalone proof.
- **m1-boundary** (M1): `sh -c 'go build -o qwenban . && { out=$(./qwenban --level 0 2>&1); rc=$?; echo "$out" | grep -q "out of range" && [ "$rc" -eq 1 ]; }'`
- **m2** (M2): `sh checks/m2.sh`
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh`
- **m8** (M1): `sh checks/m8.sh`
  - the old game unchanged: loops the old checks m1–m7 printing no FAIL, plus the headless oracle on level 1 (`--headless --level 1 --moves rr` → 10 rows + solved/not solved, exit 0). m8–m15 run alongside it under `openloop gate`.
- **m9** (M2): `sh checks/m9.sh`
  - the solver on tiny levels: the Wiki example solves to the single push, the cornered box says `no solution` exit 1.
- **m10** (M3): `sh checks/m10.sh`
  - the hint key: `h` marks the box and names the push; after a deadlock push it says `no solution from here: u undo, r restart`; `u` then `h` hints again.
- **m11** (M4): `sh checks/m11.sh`
  - play any level file: the Wiki example and the 20×10 eight-box level play to their solved status.
- **m12** (M5): `sh checks/m12.sh`
  - progress survives a restart: solving through play marks `best 1 moves` next run; data in `$XDG_DATA_HOME/qwenban/`.
- **m13** (M6): `sh checks/m13.sh`
  - bad files: no level, open level, box/goal mismatch — one error line naming file and level, exit 1, never a panic, for solve and play.
- **m14** (M7): `sh checks/m14.sh`
  - the first ten of both Boxoban sets (hard fetched from the REFERENCES.md URL) solve in seconds and every solution replays to `solved`.
- **m15** (M8): `sh checks/m15.sh`
  - docs CI release: `--version` 0.2.0, README topics, CI solver steps, v*-tag release workflow, CHANGELOG 0.2.0 section.