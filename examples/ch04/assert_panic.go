package main

import "fmt"

func main() {
	var v any = "hello"
	n := v.(int) // 1つだけ受け取る形は、型が違うと panic する
	fmt.Println(n)
}
