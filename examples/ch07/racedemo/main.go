package main

import (
	"fmt"
	"sync"
)

func main() {
	counter := 0

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1_000_000; j++ {
				counter++ // 2つのgoroutineが、同じ変数を同時に読み書きする
			}
		}()
	}
	wg.Wait()

	fmt.Println(counter) // 2000000 になってほしい
}
