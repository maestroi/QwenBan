package sokfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const wiki = `#####
#@$.#
#####`

func TestParseWikiExample(t *testing.T) {
	lvs, err := Parse(wiki)
	if err != nil {
		t.Fatal(err)
	}
	if len(lvs) != 1 {
		t.Fatalf("%d levels, want 1", len(lvs))
	}
	if lvs[0].W != 5 || lvs[0].H != 3 || lvs[0].BoxCount() != 1 {
		t.Errorf("parsed %dx%d %d boxes", lvs[0].W, lvs[0].H, lvs[0].BoxCount())
	}
}

func TestParseSeparators(t *testing.T) {
	// Two levels: one after a blank line, one after a title line and a
	// "; 1" comment header, Boxoban style.
	text := wiki + `

Some title
; 1
` + wiki + `

; 2
` + wiki
	lvs, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lvs) != 3 {
		t.Fatalf("%d levels, want 3", len(lvs))
	}
}

func TestParsePadsRaggedRows(t *testing.T) {
	text := "#####\n#@$.#\n#####"
	lvs, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(lvs) != 1 {
		t.Fatalf("%d levels, want 1", len(lvs))
	}
}

func TestParseErrors(t *testing.T) {
	for name, bad := range map[string]string{
		"empty":         "",
		"comments only": "; 0\n; 1\n",
		"not closed":    "#####\n#@$.#\n",
		"counts differ": "#######\n#@$ . .#\n#  @  #\n#######",
	} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%s: Parse accepted it", name)
		} else {
			t.Logf("%s: %v", name, err)
		}
	}
}

func TestParseNamesTheOffendingLevel(t *testing.T) {
	text := wiki + "\n\n" + "#####\n#@$.#\n" // second level not closed
	_, err := Parse(text)
	if err == nil || !strings.Contains(err.Error(), "level 2") {
		t.Errorf("err %v, want it to name level 2", err)
	}
}

func TestParseFirstReadsOnlyTheFirstLevel(t *testing.T) {
	text := wiki + "\n\n" + "#####\n#@$.#\n" // second level broken
	lv, err := ParseFirst(text)
	if err != nil {
		t.Fatal(err)
	}
	if lv.W != 5 {
		t.Errorf("width %d, want 5", lv.W)
	}
}

func TestParseFirstEmptyFile(t *testing.T) {
	if _, err := ParseFirst(""); err == nil {
		t.Error("ParseFirst accepted an empty file")
	}
}

func TestParseBoxobanFile(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "levels", "boxoban000.txt"))
	if err != nil {
		t.Fatal(err)
	}
	lvs, err := Parse(string(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(lvs) != 100 {
		t.Fatalf("%d levels, want 100", len(lvs))
	}
	for i, lv := range lvs {
		if lv.W != 10 || lv.H != 10 || lv.BoxCount() != 4 || lv.GoalCount() != 4 {
			t.Fatalf("level %d: %dx%d %d boxes %d goals", i+1, lv.W, lv.H, lv.BoxCount(), lv.GoalCount())
		}
	}
}
