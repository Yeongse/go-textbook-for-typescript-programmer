package main

import "fmt"

type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64  { return r.W * r.H }
func (r Rect) String() string { return fmt.Sprintf("Rect(%gx%g)", r.W, r.H) }

type Triangle struct{ Base, Height float64 }

func (t Triangle) Area() float64  { return t.Base * t.Height / 2 }
func (t Triangle) String() string { return fmt.Sprintf("Triangle(%g,%g)", t.Base, t.Height) }

// largest は面積がいちばん大きい図形を返す。空なら nil
func largest(shapes []Shape) Shape {
	var best Shape
	for _, s := range shapes {
		if best == nil || s.Area() > best.Area() {
			best = s
		}
	}
	return best
}

func main() {
	shapes := []Shape{Rect{2, 3}, Triangle{10, 4}, Rect{1, 1}}
	fmt.Println(largest(shapes))
	fmt.Println(largest(nil) == nil)
}
