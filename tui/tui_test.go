package tui

import (
	"testing"

	"qwenban/levels"
)

func TestAdvance(t *testing.T) {
	next, toList := advance(0)
	if next != 1 || toList {
		t.Fatalf("advance(0) = %d, %v; want 1, false", next, toList)
	}
	last := levels.Count - 1
	next, toList = advance(last)
	if !toList {
		t.Fatal("after the last level the list should open")
	}
	if next != last {
		t.Fatalf("advance(last) = %d; want %d", next, last)
	}
}
