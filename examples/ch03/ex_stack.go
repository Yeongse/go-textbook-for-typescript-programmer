package main

import "fmt"

func push(s []int, v int) []int {
	return append(s, v)
}

// pop は「縮めた slice、取り出した値、取り出せたか」を返す
func pop(s []int) ([]int, int, bool) {
	if len(s) == 0 {
		return s, 0, false
	}
	last := len(s) - 1
	return s[:last], s[last], true
}

func main() {
	var s []int
	s = push(s, 1)
	s = push(s, 2)

	var v int
	var ok bool
	s, v, ok = pop(s)
	fmt.Println(v, ok)
	s, v, ok = pop(s)
	fmt.Println(v, ok)
	_, v, ok = pop(s)
	fmt.Println(v, ok)
}
