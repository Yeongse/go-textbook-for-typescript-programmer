package main

import "fmt"

func main() {
	ch := make(chan int, 3) // 3つまでためられる

	ch <- 1
	ch <- 2
	fmt.Println(len(ch), cap(ch))

	ch <- 3 // ここまでは、受け取る相手がいなくても待たずに入る
	// ch <- 4 と書くと、空きができるまで待つ

	fmt.Println(<-ch, <-ch, <-ch) // 入れた順に出てくる
}
