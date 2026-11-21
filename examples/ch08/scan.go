package main

import (
	"fmt"
	"runtime"
	"time"
)

type Item struct {
	ID    int64
	Price int64
}

const n = 5_000_000

func gcTime() time.Duration {
	start := time.Now()
	runtime.GC()
	return time.Since(start)
}

// ポインタを含まないslice
func values() time.Duration {
	items := make([]Item, n)
	d := gcTime()
	runtime.KeepAlive(items)
	return d
}

// ポインタのslice。要素は1つずつヒープにある
func pointers() time.Duration {
	items := make([]*Item, n)
	for i := range items {
		items[i] = &Item{ID: int64(i)}
	}
	d := gcTime()
	runtime.KeepAlive(items)
	return d
}

func main() {
	fmt.Printf("[]Item  のGC: %dミリ秒\n", values().Milliseconds())
	fmt.Printf("[]*Item のGC: %dミリ秒\n", pointers().Milliseconds())
}
