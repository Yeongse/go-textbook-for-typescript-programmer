package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("timeout")

func WithTimeout[T any](d time.Duration, f func() T) (T, error) {
	ch := make(chan T, 1) // バッファ1。時間切れのあとでも、送る側が待たずに終われる
	go func() {
		ch <- f()
	}()

	select {
	case v := <-ch:
		return v, nil
	case <-time.After(d):
		var zero T
		return zero, ErrTimeout
	}
}

func main() {
	fmt.Println(WithTimeout(100*time.Millisecond, func() int {
		return 42
	}))
	fmt.Println(WithTimeout(100*time.Millisecond, func() string {
		time.Sleep(300 * time.Millisecond)
		return "遅い"
	}))
}
