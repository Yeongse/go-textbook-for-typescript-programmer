package prealloc

import "testing"

const n = 100_000

var (
	sinkS []int
	sinkM map[int]int
)

func BenchmarkGrow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkS = Grow(n)
	}
}

func BenchmarkPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkS = Prealloc(n)
	}
}

func BenchmarkMapGrow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkM = MapGrow(n)
	}
}

func BenchmarkMapPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkM = MapPrealloc(n)
	}
}
