package main

import (
	"fmt"
	"runtime"
)

var sink []byte

func main() {
	live := make([][]byte, 0, 500)
	for i := 0; i < 500; i++ {
		live = append(live, make([]byte, 100<<10)) // 生き残る50MB
	}
	for i := 0; i < 200_000; i++ {
		sink = make([]byte, 10<<10) // すぐ不要になる10KBを、合計2GBぶん
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("GCの回数: %d回、使ったメモリ: %dMB\n", m.NumGC, (m.Sys-m.HeapReleased)>>20)
	runtime.KeepAlive(live)
}
