package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// upstreamURL is the pinned Boxoban test file (REFERENCES.md).
const upstreamURL = "https://raw.githubusercontent.com/google-deepmind/boxoban-levels/" +
	"78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"

// parseUpstream splits a 000.txt-style file into puzzles: header "; N"
// followed by 10 rows. It returns nil for malformed blocks.
func parseUpstream(t *testing.T, data string) []string {
	t.Helper()
	var puzzles []string
	var cur []string
	header := -1
	for _, line := range strings.Split(data, "\n") {
		if strings.HasPrefix(line, "; ") {
			if len(cur) == 10 {
				puzzles = append(puzzles, strings.Join(cur, "\n"))
			}
			cur = nil
			if _, err := fmt.Sscanf(line, "; %d", &header); err != nil {
				t.Fatalf("bad header %q: %v", line, err)
			}
			continue
		}
		if line == "" {
			continue
		}
		cur = append(cur, line)
	}
	if len(cur) == 10 {
		puzzles = append(puzzles, strings.Join(cur, "\n"))
	}
	return puzzles
}

// fetchUpstream returns the pinned 000.txt, preferring the network and
// falling back to a local cache only when the network fails.
func fetchUpstream(t *testing.T) string {
	t.Helper()
	cache := filepath.Join(".cache", "000.txt")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(upstreamURL)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("fetch %s: status %d", upstreamURL, resp.StatusCode)
		}
		var sb strings.Builder
		if _, err := bufio.NewReader(resp.Body).WriteTo(&sb); err != nil {
			t.Fatalf("read body: %v", err)
		}
		data := sb.String()
		if err := os.MkdirAll(".cache", 0o755); err == nil {
			_ = os.WriteFile(cache, []byte(data), 0o644)
		}
		return data
	}
	t.Logf("network fetch failed (%v); falling back to cache", err)
	cached, err := os.ReadFile(cache)
	if err != nil {
		t.Fatalf("fetch %s failed and no cache: %v", upstreamURL, err)
	}
	return string(cached)
}

// TestEmbeddedLevelsSane checks the shipped levels.txt on its own terms.
func TestEmbeddedLevelsSane(t *testing.T) {
	puzzles := parseUpstream(t, levelsRaw)
	if len(puzzles) != 100 {
		t.Fatalf("embedded levels.txt holds %d puzzles, want 100", len(puzzles))
	}
	for i, p := range puzzles {
		rows := strings.Split(p, "\n")
		for y, r := range rows {
			if len(r) != 10 {
				t.Errorf("level %d row %d: %d chars, want 10", i+1, y, len(r))
			}
		}
		b, err := Parse(rows)
		if err != nil {
			t.Errorf("level %d: %v", i+1, err)
			continue
		}
		if len(b.boxes) != 4 {
			t.Errorf("level %d: %d boxes, want 4", i+1, len(b.boxes))
		}
		goals := 0
		for _, g := range b.goals {
			if g {
				goals++
			}
		}
		if goals != 4 {
			t.Errorf("level %d: %d goals, want 4", i+1, goals)
		}
	}
}

// TestLevelsMatchUpstream is ACCEPTANCE M2: every built-in level N equals
// puzzle N-1 of the pinned 000.txt, row for row.
func TestLevelsMatchUpstream(t *testing.T) {
	upstream := parseUpstream(t, fetchUpstream(t))
	if len(upstream) < 100 {
		t.Fatalf("upstream file holds %d puzzles, want at least 100", len(upstream))
	}
	embedded := parseUpstream(t, levelsRaw)
	if len(embedded) != 100 {
		t.Fatalf("embedded levels.txt holds %d puzzles, want 100", len(embedded))
	}
	for i := 0; i < 100; i++ {
		if embedded[i] != upstream[i] {
			t.Errorf("level %d (puzzle %d) differs from upstream:\n%s\nwant\n%s",
				i+1, i, embedded[i], upstream[i])
		}
	}
}

// TestLevelAccessors checks Level(n) maps levels 1-100 to puzzles 0-99.
func TestLevelAccessors(t *testing.T) {
	for n := 1; n <= 100; n++ {
		b, err := Level(n)
		if err != nil {
			t.Fatalf("Level(%d): %v", n, err)
		}
		if b.w != 10 || b.h != 10 {
			t.Errorf("Level(%d): %dx%d, want 10x10", n, b.w, b.h)
		}
	}
	if _, err := Level(0); err == nil {
		t.Error("Level(0): want error")
	}
	if _, err := Level(101); err == nil {
		t.Error("Level(101): want error")
	}
}
