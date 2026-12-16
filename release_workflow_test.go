package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// runBlocksOf extracts the `run: |` blocks of a workflow YAML in order,
// dedented — the workflow's own steps, not a hand-written mirror.
func runBlocksOf(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	var blocks []string
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(trimmed, "run:") {
			continue
		}
		if !strings.HasPrefix(trimmed, "run: |") {
			// single-line step: run: <command>
			blocks = append(blocks, strings.TrimSpace(strings.TrimPrefix(trimmed, "run:")))
			continue
		}
		indent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
		var block []string
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == "" {
				block = append(block, "")
				continue
			}
			li := len(lines[j]) - len(strings.TrimLeft(lines[j], " "))
			if li <= indent {
				break
			}
			block = append(block, lines[j][indent:])
		}
		for len(block) > 0 && block[len(block)-1] == "" {
			block = block[:len(block)-1]
		}
		if len(block) > 0 {
			blocks = append(blocks, strings.Join(block, "\n"))
		}
	}
	return blocks
}

// changelogSection returns the body of the CHANGELOG's "## <version>" section
// (heading excluded, next "## " heading stops it) — parsed here in Go,
// independently of the workflow's awk.
func changelogSection(t *testing.T, path, version string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	head := "## " + version
	var out []string
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, head) {
			in = true
			continue
		}
		if in && strings.HasPrefix(line, "## ") {
			break
		}
		if in {
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		t.Fatalf("CHANGELOG.md has no '%s' section", head)
	}
	return strings.Join(out, "\n")
}

// TestReleaseWorkflowRunsEndToEnd executes .github/workflows/release.yml's own
// run steps, in order, in a copy of the working tree with GITHUB_REF_NAME set
// to the manifest tag and a fake `gh` on PATH (no network, no push, no real
// Release): the tag guard must hold, the build must stamp the tag into
// --version and target linux/amd64 explicitly, the notes file must equal the
// CHANGELOG section, and gh must be asked to release exactly that tag, that
// binary and those notes. release_check.sh mirrors the mechanism; this test
// proves the workflow file itself, so the two cannot drift silently.
func TestReleaseWorkflowRunsEndToEnd(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	blocks := runBlocksOf(t, filepath.Join(root, ".github/workflows/release.yml"))
	if len(blocks) < 4 {
		t.Fatalf("release.yml holds %d run blocks, want >= 4 (guard, build, notes, publish)", len(blocks))
	}
	mainGo, err := os.ReadFile(filepath.Join(root, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`var version = "([^"]*)"`).FindSubmatch(mainGo)
	if m == nil || len(m[1]) == 0 {
		t.Fatal(`main.go has no 'var version = "..."' manifest version`)
	}
	manifest := string(m[1])
	ref := "v" + manifest

	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo")
	if err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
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
		dst := filepath.Join(repo, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		return os.WriteFile(dst, data, 0o644)
	}); err != nil {
		t.Fatal(err)
	}
	fakebin := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(fakebin, 0o755); err != nil {
		t.Fatal(err)
	}
	ghlog := filepath.Join(tmp, "gh.log")
	fake := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$GH_LOG_FILE\"\n"
	if err := os.WriteFile(filepath.Join(fakebin, "gh"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(),
		"GITHUB_REF_NAME="+ref,
		"GH_TOKEN=fake-token-for-the-fake-gh",
		"GH_LOG_FILE="+ghlog,
		"PATH="+fakebin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for i, b := range blocks {
		cmd := exec.Command("sh", "-e", "-c", b)
		cmd.Dir = repo
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("release.yml step %d failed: %v\n%s", i+1, err, out)
		}
	}

	var build string
	for _, b := range blocks {
		if strings.Contains(b, "go build") {
			build = b
		}
	}
	if build == "" {
		t.Fatal("release.yml has no go build step")
	}
	if !strings.Contains(build, "GOOS=linux") || !strings.Contains(build, "GOARCH=amd64") {
		t.Fatalf("build step does not target linux/amd64 explicitly:\n%s", build)
	}

	out, err := exec.Command(filepath.Join(repo, "qwenban"), "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("built binary failed: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "qwenban "+manifest {
		t.Fatalf("--version printed %q, want %q (tag not stamped)", got, "qwenban "+manifest)
	}

	notes, err := os.ReadFile(filepath.Join(repo, "release-notes.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := changelogSection(t, filepath.Join(repo, "CHANGELOG.md"), manifest)
	if strings.TrimSpace(string(notes)) != strings.TrimSpace(want) {
		t.Fatalf("release-notes.md is not the CHANGELOG %s section:\n%s\nwant:\n%s", manifest, notes, want)
	}

	logged, err := os.ReadFile(ghlog)
	if err != nil {
		t.Fatal(err)
	}
	wantLog := "release create " + ref + " qwenban --title " + ref + " --notes-file release-notes.md"
	if got := strings.TrimSpace(string(logged)); got != wantLog {
		t.Fatalf("gh was asked for:\n%s\nwant:\n%s", got, wantLog)
	}
}
