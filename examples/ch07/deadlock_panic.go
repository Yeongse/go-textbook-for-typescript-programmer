package main

import "fmt"

func main() {
	ch := make(chan int)
	ch <- 1 // 受け取る相手がいないので、永遠に待つ
	fmt.Println(<-ch)
}
