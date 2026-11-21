package main

import "fmt"

func main() {
	s := []int{10, 20, 30} // 長さを書かないと slice
	fmt.Println(s, len(s), cap(s))

	s = append(s, 40) // 結果を必ず受け取る
	fmt.Println(s, len(s), cap(s))

	m := make([]int, 3, 5) // 長さ3、容量5。中身はゼロ値
	fmt.Println(m, len(m), cap(m))

	var n []int // nil slice。そのまま append できる
	fmt.Println(n == nil, len(n))
	n = append(n, 1)
	fmt.Println(n)
}
