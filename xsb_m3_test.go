package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// M3: bad level files never panic — each gives a one-line error naming the
// file and the level, exit 1, via both solve and play. Inputs are the exact
// bad files from checks/m3.sh; the Wiki example is the known-good control.

func writeM3(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestM3EmptyFileNamesLevel(t *testing.T) {
	p := writeM3(t, "empty.xsb", "")
	_, err := ParseLevels(p)
	if err == nil {
		t.Fatal("empty file: want error")
	}
	if !strings.Contains(err.Error(), "empty.xsb") || !strings.Contains(err.Error(), "level 1") {
		t.Errorf("empty file error must name file and level 1, got: %v", err)
	}
}

func TestM3NotClosedByWalls(t *testing.T) {
	// No bottom wall: the player can walk off the map — same file as checks/m3.sh.
	p := writeM3(t, "openclose.xsb", "#####\n#@$.#\n")
	_, err := ParseLevels(p)
	if err == nil {
		t.Fatal("open level: want error")
	}
	if !strings.Contains(err.Error(), "openclose.xsb") || !strings.Contains(err.Error(), "level 1") {
		t.Errorf("open level error must name file and level 1, got: %v", err)
	}
}

func TestM3BoxGoalMismatchNamesLevel(t *testing.T) {
	p := writeM3(t, "mismatch.xsb", "#####\n#@$..# \n#####\n") // 1 box, 2 goals
	_, err := ParseLevels(p)
	if err == nil {
		t.Fatal("mismatch: want error")
	}
	if !strings.Contains(err.Error(), "mismatch.xsb") || !strings.Contains(err.Error(), "level 1") {
		t.Errorf("mismatch error must name file and level 1, got: %v", err)
	}
}

func TestM3SecondLevelErrorNumbersItTwo(t *testing.T) {
	// Two levels: the second is the bad one, so the error must say level 2.
	good := "#####\n#@$.#\n#####"
	bad := "#####\n#@$.#\n" // no bottom wall: escapes the map
	p := writeM3(t, "two.xsb", good+"\n\n"+bad+"\n")
	_, err := ParseLevels(p)
	if err == nil {
		t.Fatal("second-level bad file: want error")
	}
	if !strings.Contains(err.Error(), "level 2") {
		t.Errorf("want level 2 named, got: %v", err)
	}
}

func TestM3ClosedWikiExampleStillParses(t *testing.T) {
	// Known-good control (ACCEPTANCE M2 example): must still parse, no error.
	p := writeM3(t, "wiki.xsb", "#####\n#@$.#\n#####\n")
	levels, err := ParseLevels(p)
	if err != nil {
		t.Fatalf("closed level must parse: %v", err)
	}
	if len(levels) != 1 || levels[0] != "#####\n#@$.#\n#####" {
		t.Errorf("got %q", levels)
	}
}

func TestM3CLIOneLineExit1(t *testing.T) {
	cases := []struct{ name, content string }{
		{"empty.xsb", ""},
		{"openclose.xsb", "#####\n#@$.#\n"},
		{"mismatch.xsb", "#####\n#@$..# \n#####\n"},
	}
	for _, c := range cases {
		p := writeM3(t, c.name, c.content)
		for _, mode := range []string{"solve", "play"} {
			var out, errb bytes.Buffer
			rc := run([]string{mode, p}, &out, &errb)
			if rc != 1 {
				t.Errorf("%s %s: exit %d, want 1 (out %q err %q)", mode, c.name, rc, out.String(), errb.String())
				continue
			}
			combined := out.String() + errb.String()
			if strings.Contains(combined, "panic") || strings.Contains(combined, "goroutine") {
				t.Errorf("%s %s: panicked: %q", mode, c.name, combined)
			}
			lines := 0
			for _, l := range strings.Split(strings.TrimSpace(combined), "\n") {
				if strings.TrimSpace(l) != "" {
					lines++
				}
			}
			if lines != 1 {
				t.Errorf("%s %s: %d lines, want 1: %q", mode, c.name, lines, combined)
			}
			if !strings.Contains(combined, c.name) {
				t.Errorf("%s %s: error does not name the file: %q", mode, c.name, combined)
			}
			if !strings.Contains(combined, "level 1") {
				t.Errorf("%s %s: error does not name level 1: %q", mode, c.name, combined)
			}
		}
	}
}
