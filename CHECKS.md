# CHECKS — qwenban 0.2.0

Ground-truth checks that pass right now (2026-12-15, HEAD 349fa34). Exit 0 = pass.

- **verify-gate** (M1): `sh verify.sh` — exits 0; WEAK today: this branch has no Go sources, so it prints "verify: no Go sources yet" and gates nothing; it becomes the real gofmt/vet/build/test gate only after M1 merges the sources.
- **committed-binary** (M1): `./qwenban --version` — prints exactly `qwenban 0.1.0`; proves the v0.1.0 binary committed at the repo root runs (the game's source is not on this branch yet).
- **boxoban-inputs** (M4, M5): `sh -c 'for f in README.md unfiltered/test/000.txt hard/000.txt; do curl -fsS https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/$f | head -2 || exit 1; done'` — the pinned Boxoban files are reachable and in the right format ("# Boxoban" README, `; 0` headers, `##########` wall rows).

Weak-check note: the `[checks]` scaffold item's PLAN check was `ls checks/m*.sh` only (file-exists proves little); strengthened in PLAN.md to also require `! sh checks/m1.sh`, so a script that passes before its milestone cannot close it. verify.sh's no-op pass above is the other weak spot until M1 lands sources.
