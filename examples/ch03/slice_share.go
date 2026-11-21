package main

import "fmt"

func main() {
	arr := [5]int{10, 20, 30, 40, 50}
	s := arr[:] // 配列全体を見る slice
	t := s[1:3] // 添字1から3の手前まで

	fmt.Println(t, len(t), cap(t))

	t[0] = 99 // 同じ配列を見ているので、s からも見える
	fmt.Println(s)
	fmt.Println(arr)
}
