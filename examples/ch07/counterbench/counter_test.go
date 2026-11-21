package counterbench

import (
	"sync"
	"sync/atomic"
	"testing"
)

var (
	mu sync.Mutex
	n  int
	a  atomic.Int64
)

// Mutexで守って足す
func BenchmarkMutex(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			mu.Lock()
			n++
			mu.Unlock()
		}
	})
}

// atomicで足す
func BenchmarkAtomic(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			a.Add(1)
		}
	})
}

// 数を持つgoroutineを1つ決め、channelで「足して」と頼む
func BenchmarkChannel(b *testing.B) {
	ch := make(chan int, 128)
	done := make(chan int)
	go func() {
		total := 0
		for v := range ch {
			total += v
		}
		done <- total
	}()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ch <- 1
		}
	})
	close(ch)
	n = <-done
}
