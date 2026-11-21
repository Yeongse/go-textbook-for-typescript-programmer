package main

import (
	"fmt"
	"sync"
	"time"
)

func fetch(id int) string {
	time.Sleep(50 * time.Millisecond)
	return fmt.Sprintf("item%d", id)
}

func FetchAll(ids []int, limit int) []string {
	out := make([]string, len(ids))
	sem := make(chan struct{}, limit)

	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i] = fetch(id) // 添字で書くので、順序は入力のまま
		}()
	}
	wg.Wait()
	return out
}

func main() {
	start := time.Now()
	fmt.Println(FetchAll([]int{5, 3, 8, 1, 9, 2}, 3))
	fmt.Println(time.Since(start).Round(50 * time.Millisecond))
}
