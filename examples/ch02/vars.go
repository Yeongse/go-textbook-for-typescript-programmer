package main

import "fmt"

const Pi = 3.14

func main() {
	var count int = 10
	name := "gopher" // 型推論（関数の中だけ）
	var total int    // ゼロ値の 0 が入る
	total = count * 2

	fmt.Println(count, name, Pi, total)
}
