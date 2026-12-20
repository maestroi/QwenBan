package levels

import (
	"strings"
	"testing"
)

const sample = "; 0\n" +
	"##########\n" +
	"#        #\n" +
	"# @ $ .  #\n" +
	"#        #\n" +
	"##########\n" +
	"          \n" +
	"##########\n" +
	"##########\n" +
	"##########\n" +
	"##########\n" +
	"\n" +
	"; 1\n" +
	"##########\n" +
	"#   .    #\n" +
	"#   $    #\n" +
	"#   @    #\n" +
	"##########\n" +
	"##########\n" +
	"##########\n" +
	"##########\n" +
	"##########\n" +
	"##########\n"

func TestParse(t *testing.T) {
	got, err := Parse(sample)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0][0] != "##########" || got[0][2] != "# @ $ .  #" {
		t.Errorf("puzzle 0 rows wrong: %q", got[0])
	}
	if got[1][3] != "#   @    #" {
		t.Errorf("puzzle 1 rows wrong: %q", got[1])
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"bad header": "; 0\n" + strings.Repeat("##########\n", 10) + "bogus\n",
		"short row":  "; 0\n#########\n" + strings.Repeat("##########\n", 9),
		"long row":   "; 0\n###########\n" + strings.Repeat("##########\n", 9),
		"few rows":   "; 0\n" + strings.Repeat("##########\n", 9),
		"bad char":   "; 0\n####X#####\n" + strings.Repeat("##########\n", 9),
		"empty head": "; \n" + strings.Repeat("##########\n", 10),
	}
	for name, text := range cases {
		if _, err := Parse(text); err == nil {
			t.Errorf("%s: Parse succeeded, want error", name)
		}
	}
}

func TestEmbeddedLevels(t *testing.T) {
	if n := Count(); n != 100 {
		t.Fatalf("Count = %d, want 100", n)
	}
	for n := 1; n <= 100; n++ {
		lvl, err := Get(n)
		if err != nil {
			t.Fatalf("Get(%d): %v", n, err)
		}
		boxes, goals, players := 0, 0, 0
		for r := 0; r < 10; r++ {
			if len(lvl[r]) != 10 {
				t.Fatalf("level %d row %d length %d", n, r, len(lvl[r]))
			}
			for c := 0; c < 10; c++ {
				switch lvl[r][c] {
				case '$':
					boxes++
				case '*':
					boxes++
					goals++
				case '.':
					goals++
				case '@':
					players++
				case '+':
					players++
					goals++
				case '#', ' ':
				default:
					t.Fatalf("level %d row %d has unexpected character %q", n, r, string(lvl[r][c]))
				}
			}
		}
		if boxes != 4 || goals != 4 || players != 1 {
			t.Fatalf("level %d: boxes=%d goals=%d players=%d, want 4/4/1", n, boxes, goals, players)
		}
	}
}

func TestGetFirstAndLast(t *testing.T) {
	first, err := Get(1)
	if err != nil {
		t.Fatalf("Get(1): %v", err)
	}
	wantFirst := [10]string{
		"##########",
		"###    . #",
		"## .   $.#",
		"##    .$ #",
		"#####    #",
		"####   ###",
		"##### $###",
		"#####$ ###",
		"#####@####",
		"##########",
	}
	if first != wantFirst {
		t.Errorf("level 1 = %q, want %q", first, wantFirst)
	}
	last, err := Get(100)
	if err != nil {
		t.Fatalf("Get(100): %v", err)
	}
	wantLast := [10]string{
		"##########",
		"##### .  #",
		"### @ $$ #",
		"#####    #",
		"## #    ##",
		"##  $. $ #",
		"##   . .##",
		"##########",
		"##########",
		"##########",
	}
	if last != wantLast {
		t.Errorf("level 100 = %q, want %q", last, wantLast)
	}
	for _, n := range []int{-1, 0, 101, 1000} {
		if _, err := Get(n); err == nil {
			t.Errorf("Get(%d) succeeded, want error", n)
		}
	}
}
