package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(jobs <-chan int, results chan<- int) {
	for n := range jobs { // jobsがcloseされるまで、仕事を取り続ける
		time.Sleep(10 * time.Millisecond) // 重い処理のつもり
		results <- n * n
	}
}

func main() {
	jobs := make(chan int)
	results := make(chan int)

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ { // workerは3つ
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(jobs, results)
		}()
	}

	go func() {
		for n := 1; n <= 9; n++ {
			jobs <- n
		}
		close(jobs) // 仕事はここまで
	}()

	go func() {
		wg.Wait()
		close(results) // 全workerが終わったら、結果もここまで
	}()

	total := 0
	for r := range results {
		total += r
	}
	fmt.Println(total)
}
