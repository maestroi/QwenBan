# CHECKS.md — one acceptance check per ACCEPTANCE.md milestone, judged from
# the product (run it, drive it with `openloop play`), never from the plan or
# the author's notes. Each exits 0 exactly when its milestone is met.

- **m1** (M1): `sh checks/m1.sh`
- **m2** (M2): `sh checks/m2.sh` — one level plays and the screen is redrawn in place: a raw `script` recording of paced keys holds exactly one `\e[2J` (the entry clear, never per frame); the list footer hints w/s and Esc.
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh` — judges the shipped state: the v0.1.0 tag on origin (ls-remote) plus the published GitHub Release for it (a tag without a Release fails); fails honestly on the missing tag alone until a person pushes it.
- **release-dry-run** (M7): `sh scripts/release_check.sh` — the release workflow's mechanism (tag stamped into `--version`, CHANGELOG `## 0.1.0` notes extracted) dry-run against the manifest version; fails on a tree whose CHANGELOG lost the section.
- **release-workflow** (M7): `go test -run TestReleaseWorkflowRunsEndToEnd .` — executes release.yml's own run steps in a sandbox copy (GITHUB_REF_NAME=manifest tag, fake `gh`): guard holds, binary stamped `qwenban <version>`, build targets linux/amd64 explicitly, notes equal the CHANGELOG section, gh asked for exactly that tag+binary+notes; failed on the old release.yml (no GOOS/GOARCH).