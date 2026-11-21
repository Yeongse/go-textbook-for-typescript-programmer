package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func slowOp(ctx context.Context, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "done", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	// 100ミリ秒で打ち切る
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	fmt.Println(slowOp(ctx, 20*time.Millisecond))

	_, err := slowOp(ctx, 500*time.Millisecond)
	fmt.Println(err)
	fmt.Println(errors.Is(err, context.DeadlineExceeded))
}
