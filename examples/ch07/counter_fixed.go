package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Mutexで守る
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock() // ほかのgoroutineがLock中なら、Unlockされるまで待つ
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func main() {
	var c Counter
	var a atomic.Int64 // 1つの数なら、atomicでも守れる

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1_000_000; j++ {
				c.Inc()
				a.Add(1)
			}
		}()
	}
	wg.Wait()

	fmt.Println(c.Value(), a.Load())
}
