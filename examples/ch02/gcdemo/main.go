package main

import (
	"fmt"
	"runtime"
)

var sink []byte

func main() {
	for i := 0; i < 1_000_000; i++ {
		sink = make([]byte, 1024) // 1KBを作る。前の1KBは誰も参照しなくなる
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("確保した合計 %d MB、いまのヒープ %d MB、GC %d 回\n",
		m.TotalAlloc>>20, m.HeapAlloc>>20, m.NumGC)
}
