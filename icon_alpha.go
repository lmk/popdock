package main

// iconNeedsMask 는 알파 채널만으로는 투명도를 알 수 없을 때 true 입니다.
// 모든 픽셀이 0 이거나 모두 255 이면, 예전 아이콘처럼 마스크에 투명도가 있을 수 있습니다.
func iconNeedsMask(px []byte) bool {
	for i := 3; i < len(px); i += 4 {
		if px[i] != 0 && px[i] != 255 {
			return false
		}
	}
	return true
}

// applyMaskAlpha 는 AND 마스크로 알파를 다시 만듭니다. 마스크 0 은 불투명입니다.
func applyMaskAlpha(px, mask []byte) {
	n := len(px)
	if len(mask) < n {
		n = len(mask)
	}
	for i := 0; i+3 < n; i += 4 {
		if mask[i] == 0 {
			px[i+3] = 255
		} else {
			px[i+3] = 0
		}
	}
}
