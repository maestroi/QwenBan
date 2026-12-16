package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runReleaseCheck runs scripts/release_check.sh inside dir and returns its
// combined output and error.
func runReleaseCheck(t *testing.T, dir string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", "scripts/release_check.sh")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestReleaseDryRunOnRealTree: the dry-run of the release workflow's
// mechanism (tag stamped into --version, CHANGELOG section extracted) passes
// on the real tree — this is what a person's v0.1.0 tag will trigger.
func TestReleaseDryRunOnRealTree(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	out, err := runReleaseCheck(t, root)
	if err != nil {
		t.Fatalf("release_check on the real tree: %v\n%s", err, out)
	}
	if !strings.Contains(out, "release_check: OK") {
		t.Fatalf("no OK line:\n%s", out)
	}
	if !strings.Contains(out, "qwenban 0.1.0") {
		t.Fatalf("dry-run did not stamp the manifest version:\n%s", out)
	}
}

// TestReleaseDryRunFailsOnTamperedTree: the dry-run must fail when the
// CHANGELOG has no section for the manifest version — proof the check can
// fail, not just pass.
func TestReleaseDryRunFailsOnTamperedTree(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return rerr
		}
		if rel == ".git" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		dst := filepath.Join(tmp, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	notes, err := os.ReadFile(filepath.Join(tmp, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(notes), "## 0.1.0", "## Version 0.1.0", 1)
	if tampered == string(notes) {
		t.Fatal("CHANGELOG.md has no '## 0.1.0' heading to tamper with")
	}
	if err := os.WriteFile(filepath.Join(tmp, "CHANGELOG.md"), []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runReleaseCheck(t, tmp)
	if err == nil {
		t.Fatalf("release_check passed on a tree whose CHANGELOG lost the 0.1.0 section:\n%s", out)
	}
	if !strings.Contains(out, "release_check: FAIL") {
		t.Fatalf("failure was not reported:\n%s", out)
	}
}
