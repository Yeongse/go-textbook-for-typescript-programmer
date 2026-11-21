package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

func query(size int) (string, error) {
	ch := make(chan string, size)
	go func() {
		time.Sleep(50 * time.Millisecond) // 遅い処理
		ch <- "result"                    // 受け取る相手がいないと、ここで待ち続ける
	}()

	select {
	case v := <-ch:
		return v, nil
	case <-time.After(10 * time.Millisecond):
		return "", errors.New("timeout") // 先に帰ってしまう
	}
}

// query を100回呼んだあと、残っているgoroutineの数を返す
func leaked(size int) int {
	before := runtime.NumGoroutine()
	for i := 0; i < 100; i++ {
		_, _ = query(size)
	}
	time.Sleep(200 * time.Millisecond)
	return runtime.NumGoroutine() - before
}

func main() {
	fmt.Println("バッファなし:", leaked(0))
	fmt.Println("バッファ1つ:", leaked(1))
}
