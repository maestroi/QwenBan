package ui

import (
	"strconv"
	"strings"
	"testing"
)

// listNumbers extracts the level numbers a drawList render shows, in order.
func listNumbers(t *testing.T, sel int) []int {
	t.Helper()
	a := &app{sel: sel}
	var b strings.Builder
	a.drawList(&b)
	var nums []int
	for _, ln := range strings.Split(b.String(), "\n") {
		ln = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(ln, "\r"), clearToEnd))
		if strings.HasPrefix(ln, ">") {
			ln = strings.TrimSpace(ln[1:])
		}
		if n, err := strconv.Atoi(ln); err == nil {
			nums = append(nums, n)
		}
	}
	return nums
}

// ACCEPTANCE M2: the list shows levels 1-100 — every number the list window
// renders must be a real level, never a phantom 0 (or anything above 100).
func TestListWindowShowsOnlyRealLevels(t *testing.T) {
	for _, sel := range []int{1, 2, 50, 99, 100} {
		nums := listNumbers(t, sel)
		if len(nums) == 0 {
			t.Fatalf("sel %d: list shows no levels", sel)
		}
		for _, n := range nums {
			if n < 1 || n > 100 {
				t.Errorf("sel %d: list shows phantom level %d", sel, n)
			}
		}
	}
}

// At the top of the list the window starts at level 1 (not 0) and shows a
// full window of 12 real levels.
func TestListWindowAtTopStartsAtLevelOne(t *testing.T) {
	nums := listNumbers(t, 1)
	if len(nums) != 12 {
		t.Fatalf("sel 1: want 12 rows, got %d: %v", len(nums), nums)
	}
	if nums[0] != 1 || nums[11] != 12 {
		t.Errorf("sel 1: want levels 1..12, got %v", nums)
	}
}
