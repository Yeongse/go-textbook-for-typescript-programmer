package chanbench

import "testing"

var (
	nums = make([]int, 1_000_000)
	sink int
)

func init() {
	for i := range nums {
		nums[i] = i
	}
}

func BenchmarkSeq(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = SumSeq(nums)
	}
}

func BenchmarkPerItem(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = SumPerItem(nums, 2)
	}
}

func BenchmarkChunked(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = SumChunked(nums, 2)
	}
}
