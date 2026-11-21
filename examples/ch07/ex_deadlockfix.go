package main

import (
	"fmt"
	"sync"
)

func main() {
	results := make(chan int)

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- i * i
		}()
	}

	go func() { // 待つのは別のgoroutineに任せる
		wg.Wait()
		close(results)
	}()

	total := 0
	for v := range results { // mainは受け取りを始める
		total += v
	}
	fmt.Println(total)
}
