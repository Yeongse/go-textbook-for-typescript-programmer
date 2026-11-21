package main

import "sync"

func main() {
	m := map[int]int{}

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100_000; j++ {
				m[j] = j // 2つのgoroutineが、同じmapに書く
			}
		}()
	}
	wg.Wait()
}
