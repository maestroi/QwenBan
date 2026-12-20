package levels

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
)

const pinnedURL = "https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"

func TestCount(t *testing.T) {
	if got := Count(); got != 100 {
		t.Errorf("Count = %d, want 100", got)
	}
}

func TestLevelOutOfRange(t *testing.T) {
	for _, n := range []int{0, 101, -1} {
		if _, err := Level(n); err == nil {
			t.Errorf("Level(%d): want error", n)
		}
	}
}

// TestLevelsShape checks every built-in level is 10x10 with exactly one
// player, four boxes and four goals, per the Boxoban README.
func TestLevelsShape(t *testing.T) {
	for n := 1; n <= 100; n++ {
		rows, err := Level(n)
		if err != nil {
			t.Fatalf("Level(%d): %v", n, err)
		}
		if len(rows) != 10 {
			t.Errorf("level %d: %d rows, want 10", n, len(rows))
			continue
		}
		var boxes, goals, players int
		for _, r := range rows {
			if len(r) != 10 {
				t.Errorf("level %d: row %q is %d wide, want 10", n, r, len(r))
			}
			for _, ch := range r {
				switch ch {
				case '$':
					boxes++
				case '.':
					goals++
				case '@':
					players++
				}
			}
		}
		if boxes != 4 || goals != 4 || players != 1 {
			t.Errorf("level %d: %d boxes, %d goals, %d players; want 4/4/1", n, boxes, goals, players)
		}
	}
}

// TestMatchesPinned fetches the pinned Boxoban file and compares puzzles 0-99
// row for row against the built-in levels. It skips only when the network is
// unreachable; checks/m2.sh does the hard comparison.
func TestMatchesPinned(t *testing.T) {
	puzzles, err := fetchPuzzles(t)
	if err != nil {
		t.Skipf("cannot fetch pinned levels: %v", err)
	}
	if len(puzzles) < 100 {
		t.Fatalf("pinned file has %d puzzles, want >= 100", len(puzzles))
	}
	for n := 1; n <= 100; n++ {
		got, err := Level(n)
		if err != nil {
			t.Fatalf("Level(%d): %v", n, err)
		}
		want := puzzles[n-1]
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("level %d row %d:\n got %q\nwant %q", n, i, got[i], want[i])
			}
		}
	}
}

// fetchPuzzles reads the first 100 puzzles of the pinned file.
func fetchPuzzles(t *testing.T) ([][]string, error) {
	t.Helper()
	resp, err := http.Get(pinnedURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GET %s: %s", pinnedURL, resp.Status)
	}
	var (
		puzzles [][]string
		cur     []string
	)
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "; ") {
			if len(cur) > 0 {
				puzzles = append(puzzles, cur)
				cur = nil
			}
			if len(puzzles) == 100 {
				return puzzles, nil
			}
			continue
		}
		if line == "" {
			continue
		}
		cur = append(cur, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(cur) > 0 && len(puzzles) < 100 {
		puzzles = append(puzzles, cur)
	}
	if len(puzzles) < 100 {
		return nil, fmt.Errorf("pinned file has %d puzzles, want 100", len(puzzles))
	}
	return puzzles[:100], nil
}

// TestLicenseShipped checks the Apache-2.0 LICENSE sits next to the levels.
func TestLicenseShipped(t *testing.T) {
	if _, err := os.Stat("LICENSE"); err != nil {
		t.Errorf("levels/LICENSE missing: %v", err)
	}
}
