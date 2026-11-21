package main

import "fmt"

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func Add[T any](a, b T) T {
	return a + b // any には + が使えない型も含まれる
}

func main() {
	fmt.Println(Sum([]string{"a", "b"})) // string は Number に含まれない
	fmt.Println(Add(1, 2))
}
