package main

import "fmt"

type Counter struct {
	N int
}

func (c *Counter) Add(n int) {
	c.N += n
}

func main() {
	var c Counter

	c.Add(1) // ふつうのメソッド呼び出し

	f := (*Counter).Add // メソッド式：レシーバが第1引数の関数になる
	f(&c, 10)

	g := c.Add // メソッド値：レシーバ c を覚えた関数になる
	g(100)

	fmt.Println(c.N)
	fmt.Printf("%T\n%T\n", f, g)
}
