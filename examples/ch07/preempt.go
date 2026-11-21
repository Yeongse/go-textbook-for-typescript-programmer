package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1) // 同時に動けるgoroutineを1つに絞る

	go func() {
		for {
			// 関数も呼ばず、待ちもしない、終わらないループ
		}
	}()

	time.Sleep(50 * time.Millisecond)
	fmt.Println("mainに戻ってきた")
}
