package tui

import (
	"testing"
)

func TestAdvance(t *testing.T) {
	next, toList := advance(0, 100)
	if next != 1 || toList {
		t.Fatalf("advance(0, 100) = %d, %v; want 1, false", next, toList)
	}
	next, toList = advance(99, 100)
	if !toList {
		t.Fatal("after the last level the list should open")
	}
	if next != 99 {
		t.Fatalf("advance(99, 100) = %d; want 99", next)
	}
	next, toList = advance(0, 1)
	if !toList || next != 0 {
		t.Fatalf("advance(0, 1) = %d, %v; want 0, true", next, toList)
	}
}
