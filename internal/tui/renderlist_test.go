package tui

import (
	"strings"
	"testing"

	"qwenban/internal/levelset"
	"qwenban/internal/progress"
)

// TestRenderListSmallFileOnlyRealLevels: a 2-level own file's list must show
// only levels 1 and 2. The old code clamped the window start to
// total-pageSize (negative for a small file) and drew phantom levels
// -33…0 above level 1, breaking M5's "numbered from 1".
func TestRenderListSmallFileOnlyRealLevels(t *testing.T) {
	set := &levelset.Set{
		Name:   "qbux-fix.xsb",
		ID:     "test",
		Levels: []string{"#####\n#@$.#\n#####", "#####\n#@$.#\n#####"},
	}
	s := &session{set: set, best: map[int]progress.Result{}}
	var b strings.Builder
	renderList(&b, s, 40)
	str := b.String()
	if !strings.Contains(str, ">   1") {
		t.Errorf("level 1 not marked selected: %q", str)
	}
	if !strings.Contains(str, "    2") {
		t.Errorf("level 2 missing: %q", str)
	}
	for _, line := range strings.SplitAfter(str, "\n") {
		if strings.Contains(line, "-") && !strings.HasPrefix(line, "qwenban - ") {
			t.Errorf("phantom negative level %q drawn", line)
		}
	}
}
