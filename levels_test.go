package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// pinnedURL is the Boxoban source file pinned in REFERENCES.md.
const pinnedURL = "https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"

// fetchPinned downloads the pinned file, retrying briefly.
func fetchPinned(t *testing.T) []byte {
	t.Helper()
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		client := &http.Client{Timeout: 60 * time.Second}
		resp, err := client.Get(pinnedURL)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				body, rerr := io.ReadAll(resp.Body)
				if rerr == nil {
					return body
				}
				lastErr = rerr
			} else {
				lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			}
		} else {
			lastErr = err
		}
		time.Sleep(time.Duration(attempt+1) * 2 * time.Second)
	}
	t.Fatalf("cannot fetch pinned Boxoban file %s: %v", pinnedURL, lastErr)
	return nil
}

// parsePuzzles splits a Boxoban file into "; N" blocks of 10 rows.
func parsePuzzles(data []byte) map[int][]string {
	out := map[int][]string{}
	current := -1
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, ";") {
			var n int
			fmt.Sscanf(strings.TrimSpace(line), "; %d", &n)
			current = n
			out[n] = nil
			continue
		}
		if current < 0 || line == "" {
			continue
		}
		out[current] = append(out[current], line)
		if len(out[current]) == 10 {
			current = -1
		}
	}
	return out
}

// TestLevelsMatchBoxoban is the acceptance check for M2: every built-in
// level is the Boxoban puzzle it claims to be, row for row.
func TestLevelsMatchBoxoban(t *testing.T) {
	body := fetchPinned(t)
	fetched := parsePuzzles(body)
	for n := 1; n <= 100; n++ {
		rows, err := Level(n)
		if err != nil {
			t.Fatalf("Level(%d): %v", n, err)
		}
		want, ok := fetched[n-1]
		if !ok {
			t.Fatalf("pinned file has no puzzle %d", n-1)
		}
		for r := 0; r < 10; r++ {
			if rows[r] != want[r] {
				t.Errorf("level %d row %d:\n got %q\nwant %q", n, r, rows[r], want[r])
			}
		}
	}
}

// TestLevelsShape checks all 100 levels parse as playable 10x10 boards
// with one player, four boxes and four goals.
func TestLevelsShape(t *testing.T) {
	for n := 1; n <= 100; n++ {
		rows, err := Level(n)
		if err != nil {
			t.Fatalf("Level(%d): %v", n, err)
		}
		if _, err := NewBoard(rows); err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
		boxes, goals, players := 0, 0, 0
		for _, row := range rows {
			if len(row) != 10 {
				t.Fatalf("level %d: row %q is %d wide", n, row, len(row))
			}
			for _, c := range row {
				if c == '$' || c == '*' {
					boxes++
				}
				if c == '.' || c == '*' || c == '+' {
					goals++
				}
				if c == '@' || c == '+' {
					players++
				}
			}
		}
		if boxes != 4 || goals != 4 || players != 1 {
			t.Errorf("level %d: boxes=%d goals=%d players=%d; want 4/4/1", n, boxes, goals, players)
		}
	}
	if _, err := Level(0); err == nil {
		t.Error("Level(0) must fail")
	}
	if _, err := Level(101); err == nil {
		t.Error("Level(101) must fail")
	}
}
