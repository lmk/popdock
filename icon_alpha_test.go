package main

import "testing"

func TestOpaqueAlphaUsesMask(t *testing.T) {
	px := []byte{10, 20, 30, 255, 40, 50, 60, 255}
	if !iconNeedsMask(px) {
		t.Fatal("알파가 모두 255 이면 마스크를 봐야 합니다")
	}
	mask := []byte{0, 0, 0, 0, 255, 255, 255, 0}
	applyMaskAlpha(px, mask)
	if px[3] != 255 || px[7] != 0 {
		t.Fatalf("마스크 반영 실패: %v", px)
	}
}

func TestPartialAlphaKeepsChannel(t *testing.T) {
	px := []byte{1, 2, 3, 0, 4, 5, 6, 128}
	if iconNeedsMask(px) {
		t.Fatal("중간 알파가 있으면 알파 채널을 써야 합니다")
	}
}
