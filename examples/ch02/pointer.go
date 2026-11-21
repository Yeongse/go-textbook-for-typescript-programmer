package main

import "fmt"

func incValue(n int) {
	n++ // コピーを増やしているだけ
}

func incPointer(p *int) {
	*p++ // p が指す先を増やす
}

func main() {
	x := 1
	incValue(x)
	fmt.Println(x)

	incPointer(&x) // &x は x のアドレス
	fmt.Println(x)

	p := &x
	*p = 10 // p 経由で x を書き換える
	fmt.Println(x, *p)

	var q *int // ポインタのゼロ値は nil
	fmt.Println(q == nil)
}
