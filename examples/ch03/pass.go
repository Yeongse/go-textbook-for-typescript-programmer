package main

import "fmt"

func addOne(m map[string]int) {
	m["x"]++ // 呼び出し元の map が変わる
}

func setFirst(s []int) {
	s[0] = 100 // 同じ配列を見ているので、呼び出し元にも見える
}

func appendOne(s []int) {
	s = append(s, 1) // 手元のヘッダが変わるだけ
}

func main() {
	m := map[string]int{}
	addOne(m)
	fmt.Println(m)

	s := []int{1, 2, 3}
	setFirst(s)
	fmt.Println(s)

	appendOne(s)
	fmt.Println(s, len(s))
}
