package genbench

type Number interface {
	~int | ~int64 | ~float64
}

// int 専用
func SumInts(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

// ジェネリクス
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// any の slice。取り出すたびに型アサーションが要る
func SumAny(xs []any) int {
	total := 0
	for _, x := range xs {
		total += x.(int)
	}
	return total
}
