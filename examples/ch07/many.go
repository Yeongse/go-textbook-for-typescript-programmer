package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	const n = 100_000
	stop := make(chan struct{})
	var wg sync.WaitGroup

	start := time.Now()
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-stop // closeされるまで待つ
		}()
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)

	fmt.Println("goroutineの数:", runtime.NumGoroutine())
	fmt.Printf("起動にかかった時間: %dミリ秒\n", elapsed.Milliseconds())
	fmt.Printf("1つあたりのメモリ: 約%.1fKB\n", float64(after.Sys-before.Sys)/n/1024)

	close(stop)
	wg.Wait()
}
