package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	sem := make(chan struct{}, 3) // 枠は3つ

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		running int
		peak    int
	)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			sem <- struct{}{}        // 枠を1つ取る。空きがなければ待つ
			defer func() { <-sem }() // 枠を返す

			mu.Lock()
			running++
			peak = max(peak, running)
			mu.Unlock()

			time.Sleep(20 * time.Millisecond) // 重い処理のつもり

			mu.Lock()
			running--
			mu.Unlock()
		}()
	}
	wg.Wait()

	fmt.Println("同時に動いた数の最大:", peak)
}
