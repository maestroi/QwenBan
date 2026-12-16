package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// --help and -h must print a one-screen usage (keys, flags, level range)
// and exit 0, not fail with "unknown flag".
func TestHelpFlag(t *testing.T) {
	for _, arg := range []string{"--help", "-h"} {
		var out, errb bytes.Buffer
		code := run([]string{arg}, os.Stdin, &out, &errb)
		if code != 0 {
			t.Errorf("%s: exit code %d, want 0 (stderr %q)", arg, code, errb.String())
			continue
		}
		usage := out.String()
		if !strings.Contains(usage, "level") {
			t.Errorf("%s: usage must mention level (PLAN check greps -i level)", arg)
		}
		if !strings.Contains(usage, "1..100") {
			t.Errorf("%s: usage must state the level range 1..100, got:\n%s", arg, usage)
		}
		for _, want := range []string{"--level", "--headless", "--moves", "--version"} {
			if !strings.Contains(usage, want) {
				t.Errorf("%s: usage must list flag %s, got:\n%s", arg, want, usage)
			}
		}
		for _, want := range []string{"undo", "quit"} {
			if !strings.Contains(usage, want) {
				t.Errorf("%s: usage must document the %s key, got:\n%s", arg, want, usage)
			}
		}
		if n := strings.Count(usage, "\n"); n > 40 {
			t.Errorf("%s: usage is %d lines, must fit one screen (<=40)", arg, n)
		}
		if errb.Len() != 0 {
			t.Errorf("%s: usage must go to stdout, got stderr %q", arg, errb.String())
		}
	}
}

// Help wins over other flags: `--headless --level 1 --help` still exits 0
// with usage, so a stray --help never starts a game.
func TestHelpBeatsOtherFlags(t *testing.T) {
	var out, errb bytes.Buffer
	code := run([]string{"--headless", "--level", "1", "--help"}, os.Stdin, &out, &errb)
	if code != 0 {
		t.Errorf("exit code %d, want 0 (stderr %q)", code, errb.String())
	}
	if !strings.Contains(out.String(), "1..100") {
		t.Errorf("want usage, got:\n%s", out.String())
	}
}
