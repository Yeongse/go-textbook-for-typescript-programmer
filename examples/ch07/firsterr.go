package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func task(ctx context.Context, id int) error {
	select {
	case <-time.After(time.Duration(id) * 100 * time.Millisecond):
		if id == 2 {
			return errors.New("失敗")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err() // 止まれと言われたので、途中でやめる
	}
}

func runAll(ctx context.Context, n int) []error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = task(ctx, i+1)
			if errs[i] != nil {
				cancel() // 1つ失敗したら、残りに止まるよう伝える
			}
		}()
	}
	wg.Wait()
	return errs
}

func main() {
	start := time.Now()
	for i, err := range runAll(context.Background(), 4) {
		fmt.Printf("task %d: %v\n", i+1, err)
	}
	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
