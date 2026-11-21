package main

import (
	"container/list"
	"fmt"
)

type entry struct {
	key, val int
}

type LRU struct {
	cap   int
	order *list.List            // 先頭が、いちばん最近使ったもの
	items map[int]*list.Element // キー → リストの要素
}

func NewLRU(capacity int) *LRU {
	return &LRU{cap: capacity, order: list.New(), items: map[int]*list.Element{}}
}

func (c *LRU) Get(key int) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el) // 使ったので、先頭へ
	return el.Value.(entry).val, true
}

func (c *LRU) Put(key, val int) {
	if el, ok := c.items[key]; ok {
		el.Value = entry{key, val}
		c.order.MoveToFront(el)
		return
	}
	if c.order.Len() == c.cap {
		oldest := c.order.Back() // 末尾が、いちばん長く使っていないもの
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(entry).key)
	}
	c.items[key] = c.order.PushFront(entry{key, val})
}

func main() {
	c := NewLRU(2)
	c.Put(1, 100)
	c.Put(2, 200)
	fmt.Println(c.Get(1)) // 1を使う
	c.Put(3, 300)         // 容量を超える。使っていない2が追い出される
	fmt.Println(c.Get(2))
	fmt.Println(c.Get(3))
}
