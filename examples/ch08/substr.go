package main

import (
	"fmt"
	"runtime"
	"strings"
)

func liveMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

func load() string {
	return strings.Repeat("x", 64<<20) // 64MBの文字列を読み込んだつもり
}

func main() {
	head := load()[:8] // 先頭の8バイトだけ使う
	fmt.Printf("切り出したまま: %dMB\n", liveMB())

	head = strings.Clone(head) // 8バイトぶんを新しく確保して写す
	fmt.Printf("Cloneしたあと: %dMB\n", liveMB())

	fmt.Println(len(head))
}
