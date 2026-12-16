# CHECKS.md

Ground-truth checks that run today; each command exits 0 exactly when it passes. Build first with `go build -o qwenban .` (the binary is gitignored).

- **move-consistency-28key**: `./qwenban --headless --level 1 --moves "uuuuurullrrrlddruulddlddruuu" | grep -o '[@+]' | wc -l | grep -qx 1`
- **player-on-goal-plus**: `./qwenban --headless --level 1 --moves "uuuuurulll" | sed -n '3p' | grep -q '+'`
- **verified-solution-32**: `./qwenban --headless --level 1 --moves "urUUUUdrrululllrddrdddlUUUUlurrr" | tail -n1 | grep -qx solved`
