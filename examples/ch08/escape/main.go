package main

import "fmt"

type Point struct{ X, Y int }

// 値を返す
func byValue() Point {
	p := Point{1, 2}
	return p
}

// ポインタを返す
func byPointer() *Point {
	p := Point{1, 2}
	return &p
}

// interfaceの引数に渡す
func toInterface() {
	p := Point{1, 2}
	fmt.Println(p)
}

// クロージャが変数をつかむ
func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// 大きさが実行時に決まる
func dynamic(n int) int {
	s := make([]int, n)
	return len(s)
}

// 大きさがコンパイル時に決まる
func fixed() int {
	s := make([]int, 8)
	return len(s)
}

func main() {
	byValue()
	byPointer()
	toInterface()
	counter()
	dynamic(8)
	fixed()
}
