package main

import "fmt"

type Counter struct {
	N int
}

// c は、この関数の中だけで使われる
func sumLocal() int {
	c := Counter{N: 1}
	p := &c // アドレスを取っても、外に出なければスタックに置ける
	p.N++
	return p.N
}

// c のアドレスを返す。関数を抜けたあとも使われる
func newCounter() *Counter {
	c := Counter{N: 1}
	return &c
}

func main() {
	fmt.Println(sumLocal(), newCounter().N)
}
