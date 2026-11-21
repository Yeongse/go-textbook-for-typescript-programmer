package main

import "fmt"

type Counter struct {
	N int
}

func (c Counter) IncValue() { // 値レシーバ：c は呼び出し元のコピー
	c.N++
}

func (c *Counter) IncPointer() { // ポインタレシーバ：c は呼び出し元を指す
	c.N++
}

func main() {
	var c Counter

	c.IncValue()
	fmt.Println(c.N)

	c.IncPointer() // (&c).IncPointer() の省略形
	fmt.Println(c.N)

	p := &c
	p.IncValue() // (*p).IncValue() の省略形。やはりコピーが増えるだけ
	p.IncPointer()
	fmt.Println(c.N)
}
