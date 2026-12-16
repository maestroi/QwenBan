package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// m7ReleaseWork builds the sandbox the Release gate needs: a clone whose
// origin (a sibling clone) already carries the v0.1.0 tag, with the working
// tree's checks/m7.sh copied in. No push happens anywhere (the loop never
// pushes, and neither may a test).
func m7ReleaseWork(t *testing.T) string {
	t.Helper()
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
	return dst
}

// runM7Env runs checks/m7.sh in the sandbox with extra environment (the
// QWENBAN_REL_URL seam points the Release query at a fake API).
func runM7Env(t *testing.T, work string, env ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", "checks/m7.sh")
	cmd.Dir = work
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestM7JudgesReleaseState: the tag is pushed but no GitHub Release exists
// (the API answers 404) — the milestone is "shipped as release", so m7.sh
// must fail. The old m7.sh judged only the tag and passed here (RED on old
// code: it never queried the Release).
func TestM7JudgesReleaseState(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()
	work := m7ReleaseWork(t)
	out, err := runM7Env(t, work, "QWENBAN_REL_URL="+srv.URL+"/releases/tags/v0.1.0")
	if err == nil {
		t.Fatalf("m7.sh passed with the tag pushed but no GitHub Release (API 404):\n%s", out)
	}
	if !strings.Contains(out, "no GitHub Release") {
		t.Fatalf("missing honest failure line:\n%s", out)
	}
}

// TestM7PassesWhenReleasePublished: tag pushed AND the GitHub Release for
// it exists (API 200) — the shipped state the check judges — passes.
func TestM7PassesWhenReleasePublished(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.1.0"}`))
	}))
	defer srv.Close()
	work := m7ReleaseWork(t)
	out, err := runM7Env(t, work, "QWENBAN_REL_URL="+srv.URL+"/releases/tags/v0.1.0")
	if err != nil {
		t.Fatalf("m7.sh failed with tag + Release published:\n%s", out)
	}
	if !strings.Contains(out, "m7: OK") {
		t.Fatalf("no OK line:\n%s", out)
	}
}
