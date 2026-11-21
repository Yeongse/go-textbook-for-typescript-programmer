package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Rect struct {
	W, H float64
}

func (r Rect) Area() float64 {
	return r.W * r.H
}

type Circle struct {
	R float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.R * c.R
}

func total(shapes []Shape) float64 {
	sum := 0.0
	for _, s := range shapes {
		sum += s.Area() // 中身の型に応じたメソッドが呼ばれる
	}
	return sum
}

func main() {
	// Rect も Circle も、Shape を実装するとはどこにも書いていない
	shapes := []Shape{Rect{2, 3}, Circle{1}}
	fmt.Printf("%.2f\n", total(shapes))
}
