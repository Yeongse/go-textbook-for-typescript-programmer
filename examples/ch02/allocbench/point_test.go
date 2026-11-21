package allocbench

import "testing"

var (
	sinkV Point
	sinkP *Point
)

func BenchmarkValue(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkV = NewValue(i)
	}
}

func BenchmarkPointer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkP = NewPointer(i)
	}
}
