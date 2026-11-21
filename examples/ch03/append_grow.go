package main

import "fmt"

func main() {
	var s []int
	prev := -1
	for i := 0; i < 2000; i++ {
		s = append(s, i)
		if cap(s) != prev { // 容量が変わった＝配列を作り直した
			fmt.Printf("len=%4d cap=%4d\n", len(s), cap(s))
			prev = cap(s)
		}
	}
}
