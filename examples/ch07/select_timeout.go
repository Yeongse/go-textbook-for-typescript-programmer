package main

import (
	"fmt"
	"time"
)

// d だけ待ってから結果を送るchannelを返す
func slow(d time.Duration) <-chan string {
	ch := make(chan string, 1)
	go func() {
		time.Sleep(d)
		ch <- "done"
	}()
	return ch
}

func main() {
	select { // 先に進めるようになったcaseが1つ選ばれる
	case msg := <-slow(50 * time.Millisecond):
		fmt.Println("届いた:", msg)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("時間切れ")
	}

	select {
	case msg := <-slow(300 * time.Millisecond):
		fmt.Println("届いた:", msg)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("時間切れ")
	}

	ch := make(chan int)
	select {
	case v := <-ch:
		fmt.Println(v)
	default: // どのcaseもすぐには進めないとき
		fmt.Println("まだ何も来ていない")
	}
}
