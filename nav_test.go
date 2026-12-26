package main

import "testing"

func TestNextHoverStartsAtEnds(t *testing.T) {
	if got := nextHover(-1, 3, 1); got != 0 {
		t.Fatalf("첫 아래 키: %d", got)
	}
	if got := nextHover(-1, 3, -1); got != 2 {
		t.Fatalf("첫 위 키는 마지막 항목이어야 합니다: %d", got)
	}
	if got := nextHover(0, 3, -1); got != 2 {
		t.Fatalf("첫 항목에서 위로: %d", got)
	}
	if got := nextHover(2, 3, 1); got != 0 {
		t.Fatalf("마지막에서 아래로: %d", got)
	}
	if got := nextHover(-1, 0, 1); got != -1 {
		t.Fatalf("빈 목록: %d", got)
	}
}
