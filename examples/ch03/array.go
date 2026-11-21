package main

import "fmt"

func main() {
	a := [3]int{1, 2, 3}
	b := a // 全要素をコピーする
	b[0] = 9

	fmt.Println(a, b)
	fmt.Println(a == [3]int{1, 2, 3}) // 中身で比較できる
	fmt.Println(len(a))
}
