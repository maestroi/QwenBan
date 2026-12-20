package tui

import "testing"

func TestArrowKey(t *testing.T) {
	cases := map[byte]keyKind{'A': kUp, 'B': kDown, 'C': kRight, 'D': kLeft, 'Z': kNone}
	for c, want := range cases {
		if got := arrowKey(c); got != want {
			t.Errorf("arrowKey(%q) = %v, want %v", string(c), got, want)
		}
	}
}

func TestLower(t *testing.T) {
	cases := map[byte]byte{'A': 'a', 'Z': 'z', 'a': 'a', '5': '5', ' ': ' '}
	for in, want := range cases {
		if got := lower(in); got != want {
			t.Errorf("lower(%q) = %q, want %q", string(in), string(got), string(want))
		}
	}
}
