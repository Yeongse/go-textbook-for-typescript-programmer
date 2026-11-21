package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	p := Point{X: 1, Y: 2}
	q := p // 全フィールドをコピーする
	q.X = 100
	fmt.Println(p, q)

	fmt.Println(q == Point{X: 100, Y: 2}) // 中身で比較できる

	pp := &p // 共有したいときはポインタ
	pp.X = 7 // (*pp).X = 7 の省略形
	fmt.Println(p)

	var zero Point // フィールドがすべてゼロ値
	fmt.Printf("%+v\n", zero)
}
