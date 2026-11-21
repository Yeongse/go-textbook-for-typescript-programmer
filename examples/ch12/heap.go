package main

import (
	"container/heap"
	"fmt"
)

type item struct {
	val   int
	count int
}

// 出現回数の少ないものが先頭に来るヒープ
type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].count < h[j].count }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}

// 出現回数の多い順に、k個の値を返す
func topK(nums []int, k int) []int {
	count := map[int]int{}
	for _, n := range nums {
		count[n]++
	}

	h := &minHeap{}
	for val, c := range count {
		heap.Push(h, item{val, c})
		if h.Len() > k {
			heap.Pop(h) // いちばん少ないものを捨てる。ヒープにはk個だけ残る
		}
	}

	out := make([]int, h.Len())
	for i := len(out) - 1; i >= 0; i-- { // 少ない順に出てくるので、後ろから詰める
		out[i] = heap.Pop(h).(item).val
	}
	return out
}

func main() {
	fmt.Println(topK([]int{1, 1, 1, 2, 2, 3, 4, 4, 4, 4}, 2))
}
