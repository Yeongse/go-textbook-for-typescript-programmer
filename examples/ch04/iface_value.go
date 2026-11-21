package main

import (
	"fmt"
	"unsafe"
)

type Shape interface {
	Area() float64
}

type Rect struct {
	W, H float64
}

func (r Rect) Area() float64 { return r.W * r.H }

type Square struct {
	Side float64
}

func (s Square) Area() float64 { return s.Side * s.Side }

func main() {
	var s Shape
	fmt.Println(unsafe.Sizeof(s), s == nil) // 中身が空でも大きさは同じ

	s = Rect{2, 3}
	fmt.Printf("%T %v %v\n", s, s, s.Area())

	s = Square{4} // 同じ変数に、別の型の値を入れられる
	fmt.Printf("%T %v %v\n", s, s, s.Area())
}
