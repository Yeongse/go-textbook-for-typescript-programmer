package recvbench

import "testing"

var (
	small Small
	big   Big
	sink  int
)

func BenchmarkSmallValue(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = small.SumValue()
	}
}

func BenchmarkSmallPointer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = small.SumPointer()
	}
}

func BenchmarkBigValue(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = big.SumValue()
	}
}

func BenchmarkBigPointer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = big.SumPointer()
	}
}
