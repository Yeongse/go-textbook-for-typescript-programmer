package main

import (
	"fmt"
	"runtime"
)

type Cache struct {
	limit int // 0なら無制限
	data  map[int][]byte
}

func (c *Cache) Put(key int, v []byte) {
	if c.limit > 0 && len(c.data) >= c.limit {
		for k := range c.data { // どれか1つを捨てる
			delete(c.data, k)
			break
		}
	}
	c.data[key] = v
}

func liveMB() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

func run(limit int) uint64 {
	c := &Cache{limit: limit, data: map[int][]byte{}}
	for req := 0; req < 100_000; req++ {
		c.Put(req, make([]byte, 1024)) // リクエストごとに1KBを入れる
	}
	mb := liveMB()
	runtime.KeepAlive(c)
	return mb
}

func main() {
	fmt.Printf("上限なし: %dMB\n", run(0))
	fmt.Printf("上限1000件: %dMB\n", run(1000))
}
