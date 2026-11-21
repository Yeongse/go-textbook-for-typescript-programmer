package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for i := 1; ; i++ {
		select {
		case <-ctx.Done(): // 「止まれ」の合図
			fmt.Println("worker: 止まる:", ctx.Err())
			return
		case <-ticker.C:
			fmt.Println("worker: 仕事", i)
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		defer close(done)
		worker(ctx)
	}()

	time.Sleep(250 * time.Millisecond)
	cancel() // 合図を送る
	<-done   // workerが止まるのを待つ
	fmt.Println("main: 終わり")
}
