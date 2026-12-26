package main

// nextHover 는 방향키로 옮긴 선택 위치를 돌려줍니다.
// 아직 고른 항목이 없으면(hover < 0) 아래 키는 첫 항목, 위 키는 마지막 항목입니다.
func nextHover(hover, n, delta int) int {
	if n <= 0 {
		return -1
	}
	if hover < 0 || hover >= n {
		if delta < 0 {
			return n - 1
		}
		return 0
	}
	return (hover + delta + n) % n
}
