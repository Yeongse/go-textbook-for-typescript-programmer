package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// 待ちのない、CPUを使い続ける計算
func work() int {
	n := 0
	for i := 0; i < 400_000_000; i++ {
		n += i % 7
	}
	return n
}

func main() {
	fmt.Println("同時に実行できる数:", runtime.GOMAXPROCS(0))

	start := time.Now()
	for range 4 {
		work()
	}
	seq := time.Since(start)

	start = time.Now()
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			work()
		}()
	}
	wg.Wait()
	par := time.Since(start)

	fmt.Printf("順番に4回: %dミリ秒\n", seq.Milliseconds())
	fmt.Printf("goroutineで4つ: %dミリ秒\n", par.Milliseconds())
}
