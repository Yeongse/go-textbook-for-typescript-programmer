package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	start := time.Now()

	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() { // goroutine を1つ起動する
			defer wg.Done()
			time.Sleep(100 * time.Millisecond) // 普通に呼んで待つ
		}()
	}
	wg.Wait() // 1000個が終わるのを待つ

	ms := time.Since(start).Round(10 * time.Millisecond).Milliseconds()
	fmt.Printf("1000個が約%dミリ秒で終わった\n", ms)
}
