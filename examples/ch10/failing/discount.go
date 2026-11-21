package failing

// Discount は、会員なら2割引き、そうでなければ1割引きの値段を返す。
func Discount(price int, member bool) int {
	if member {
		return price * 9 / 10 // バグ：1割しか引いていない
	}
	return price * 9 / 10
}
