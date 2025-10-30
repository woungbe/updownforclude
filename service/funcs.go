package service

// 반대 포지션 처리
func OtherSide(side string) string {
	if side == "LONG" {
		return "SHORT"
	}
	return "LONG"
}