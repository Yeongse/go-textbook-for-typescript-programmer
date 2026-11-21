package main

import (
	"fmt"
	"runtime"
	"time"
)

type Node struct {
	next *Node
	val  [6]int64
}

func main() {
	// ポインタでつながった、生き残るデータを作る
	var head *Node
	for i := 0; i < 2_000_000; i++ {
		head = &Node{next: head}
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("生きているヒープ: 約%dMB\n", m.HeapAlloc>>20)

	start := time.Now()
	runtime.GC() // GCを1回、終わるまで走らせる
	total := time.Since(start)

	runtime.ReadMemStats(&m)
	pause := time.Duration(m.PauseNs[(m.NumGC+255)%256])
	fmt.Printf("GC1回にかかった時間: %dミリ秒\n", total.Milliseconds())
	fmt.Printf("そのうち全体を止めた時間: %dマイクロ秒\n", pause.Microseconds())

	runtime.KeepAlive(head)
}
