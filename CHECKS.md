# CHECKS.md

Ground-truth checks that run today; each command exits 0 exactly when it passes. Build first with `go build -o qwenban .` (the binary is gitignored).

- **move-consistency-28key**: `./qwenban --headless --level 1 --moves "uuuuurullrrrlddruulddlddruuu" | grep -o '[@+]' | wc -l | grep -qx 1`
- **player-on-goal-plus**: `./qwenban --headless --level 1 --moves "uuuuurulll" | sed -n '3p' | grep -q '+'`
- **verified-solution-32**: `./qwenban --headless --level 1 --moves "urUUUUdrrululllrddrdddlUUUUlurrr" | tail -n1 | grep -qx solved`
- **m1** (M1): `sh checks/m1.sh`
- **m2** (M2): `sh checks/m2.sh`
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh`
- **m8** (M8): `sh checks/m8.sh`
