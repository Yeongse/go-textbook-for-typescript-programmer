package main

import "fmt"

type Box[T any] struct {
	v T
}

// メソッドではなく、関数として書く
func MapBox[T, U any](b Box[T], f func(T) U) Box[U] {
	return Box[U]{f(b.v)}
}

func main() {
	b := MapBox(Box[int]{21}, func(n int) string { return fmt.Sprint(n * 2) })
	fmt.Printf("%T %v\n", b, b)
}
