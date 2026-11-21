// Package tax は税額を計算する。order パッケージの中だけで使う。
package tax

func Of(amount int64) int64 {
	return amount / 10
}
