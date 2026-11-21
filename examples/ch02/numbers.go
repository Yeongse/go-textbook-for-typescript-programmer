package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(7 / 2)   // 整数どうしの割り算は整数
	fmt.Println(7.0 / 2) // 小数の定数が混ざると float64
	fmt.Println(7 % 2)

	a := 7
	b := 2.0
	fmt.Println(float64(a) / b) // 型は自分でそろえる

	var small int8 = 127
	small++ // 上限を超えると折り返す
	fmt.Println(small)

	fmt.Println(math.MaxInt64)

	x, y := 0.1, 0.2
	fmt.Println(x + y)
}
