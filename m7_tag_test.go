package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitIn runs a git command in dir ("" = cwd) and fails the test on error.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// m7Work clones the current tree into a fresh dir and points its origin at
// the given path. No push is involved anywhere (the loop never pushes, and
// neither may a test): a clone from a local path is enough to give the
// sandbox a real origin whose tag state we control.
func m7Work(t *testing.T, origin string) string {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	work := filepath.Join(tmp, "work")
	gitIn(t, "", "clone", "-q", root, work)
	if origin != "" {
		gitIn(t, work, "remote", "set-url", "origin", origin)
	}
	return work
}

func runM7(t *testing.T, work string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", "checks/m7.sh")
	cmd.Dir = work
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// copyM7Script copies the working tree's checks/m7.sh into the sandbox —
// the clone carries the committed version, but the test must judge the
// script as it is now (red on the old script, green on the new one).
func copyM7Script(t *testing.T, work string) {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "checks", "m7.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "checks", "m7.sh"), data, 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestM7TagGateNeedsRemoteTag: a v0.1.0 tag that exists only in the local
// clone means nothing was pushed, so no GitHub Release exists — m7.sh must
// fail. (The old m7.sh judged the local tag and passed here.)
func TestM7TagGateNeedsRemoteTag(t *testing.T) {
	tmp := t.TempDir()
	empty := filepath.Join(tmp, "empty.git")
	gitIn(t, "", "init", "-q", "--bare", empty)
	work := m7Work(t, empty)
	gitIn(t, work, "-c", "user.name=openloop", "-c", "user.email=openloop@localhost", "tag", "v0.1.0")
	copyM7Script(t, work)
	out, err := runM7(t, work)
	if err == nil {
		t.Fatalf("m7.sh passed with a local-only tag (nothing pushed, no Release exists):\n%s", out)
	}
	if !strings.Contains(out, "tag v0.1.0 not pushed") {
		t.Fatalf("missing honest failure line:\n%s", out)
	}
}

// TestM7TagGatePassesOnRemoteTag: with v0.1.0 present on origin, m7.sh
// passes — the state a person's merge+tag produces. The origin here is a
// sibling clone that carries the tag; no push happens.
func TestM7TagGatePassesOnRemoteTag(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	gitIn(t, "", "clone", "-q", root, src)
	gitIn(t, src, "-c", "user.name=openloop", "-c", "user.email=openloop@localhost", "tag", "v0.1.0")
	dst := filepath.Join(tmp, "dst")
	gitIn(t, "", "clone", "-q", src, dst) // dst's origin is src, which has the tag
	copyM7Script(t, dst)
	out, err := runM7(t, dst)
	if err != nil {
		t.Fatalf("m7.sh failed with the remote tag present:\n%s", out)
	}
	if !strings.Contains(out, "m7: OK") {
		t.Fatalf("no OK line:\n%s", out)
	}
}
