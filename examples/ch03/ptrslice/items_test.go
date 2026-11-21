package ptrslice

import "testing"

const n = 100_000

var (
	sinkV   []Item
	sinkP   []*Item
	sinkSum int
)

func BenchmarkBuildValues(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkV = Values(n)
	}
}

func BenchmarkBuildPointers(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkP = Pointers(n)
	}
}

func BenchmarkSumValues(b *testing.B) {
	s := Values(n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkSum = SumValues(s)
	}
}

func BenchmarkSumPointers(b *testing.B) {
	s := Pointers(n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkSum = SumPointers(s)
	}
}
