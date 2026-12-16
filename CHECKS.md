# CHECKS.md — qwenban acceptance checks

Each check exits 0 exactly when its milestone holds, judged from the
product as a person sees it: the built binary (`go build -o qwenban .`),
the TUI driven with `openloop play`, tmux for the one resize a person
would drag. None needs a merge, a pushed tag or a published release.
Run them all with `openloop gate`.

- **m1** (M1): `sh checks/m1.sh`
  - weak: non-tty only — `--level 0` fails there on the terminal ioctl, not the level range, and on a tty it opens the list (ux verdict + lead pty probe 2026-12-16); the M1-boundary item's check is the real proof, and m1 passes for the right reason once range validation precedes terminal init.
- **m2** (M2): `sh checks/m2.sh`
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh`