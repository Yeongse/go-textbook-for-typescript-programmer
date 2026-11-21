package main

import (
	"fmt"
	"runtime"
	"slices"
)

// 100MBのデータを読み込んだつもり
func load() []byte {
	return make([]byte, 100<<20)
}

// GCを実行してから、ヒープの使用量をMBで返す
func heapMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

func main() {
	head := load()[:10] // 先頭の10バイトだけを残す
	fmt.Println("スライス式で残す:", heapMB(), "MB")
	fmt.Println(len(head), head[0])

	head = slices.Clone(load()[:10]) // 10バイトを新しい配列にコピーして残す
	fmt.Println("コピーして残す:", heapMB(), "MB")
	fmt.Println(len(head), head[0])
}
