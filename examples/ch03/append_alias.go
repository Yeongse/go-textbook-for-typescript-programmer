package main

import (
	"fmt"
	"slices"
)

func main() {
	a := make([]int, 3, 5)
	copy(a, []int{1, 2, 3})

	b := append(a, 4) // 容量に空きがあるので、同じ配列の添字3に書く
	c := append(a, 5) // 同じ添字3を上書きする
	fmt.Println(b, c)

	// 対策1：容量を長さと同じに切り詰めてから append する
	a2 := a[:3:3]
	d := append(a2, 6) // 空きがないので新しい配列になる
	e := append(a2, 7)
	fmt.Println(d, e)

	// 対策2：最初にコピーを作る
	f := append(slices.Clone(a), 8)
	fmt.Println(f, a)
}
