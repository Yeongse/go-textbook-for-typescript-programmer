package main

import (
	"fmt"
	"math"
)

func main() {
	n := math.MaxInt
	fmt.Println(n)
	n++ // 上限を超える。エラーにもpanicにもならない
	fmt.Println(n)

	var small int8 = 127
	small++
	fmt.Println(small)

	lo, hi := math.MaxInt-10, math.MaxInt
	fmt.Println((lo+hi)/2, lo+(hi-lo)/2) // 真ん中を求める2つの書き方
}
