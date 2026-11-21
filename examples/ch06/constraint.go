package main

import (
	"cmp"
	"fmt"
)

// 型制約：T に入れてよい型の集まりを、interface で書く
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T // T のゼロ値
	for _, x := range xs {
		total += x // Number の型はどれも + が使える
	}
	return total
}

// cmp.Ordered は、< や > で比べられる型の集まり
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

type Money int64 // 基底型が int64 なので、~int64 に含まれる

func main() {
	fmt.Println(Sum([]int{1, 2, 3}))
	fmt.Println(Sum([]float64{1.5, 2.5}))
	fmt.Println(Sum([]Money{100, 200}))

	fmt.Println(Max(3, 7), Max("go", "ts"))
}
