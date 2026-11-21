package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string) // stringを運ぶchannel

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch <- "結果" // 送る。受け取る相手が現れるまで、ここで待つ
	}()

	fmt.Println("待っている")
	msg := <-ch // 受け取る。届くまで、ここで待つ
	fmt.Println(msg)
}
