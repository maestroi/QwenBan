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