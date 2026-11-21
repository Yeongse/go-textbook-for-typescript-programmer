package genbench

import "testing"

const n = 10_000

var (
	ints []int
	anys []any
	sink int
)

func init() {
	for i := 0; i < n; i++ {
		ints = append(ints, i)
		anys = append(anys, i)
	}
}

func BenchmarkSumInts(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = SumInts(ints)
	}
}

func BenchmarkSumGeneric(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = Sum(ints)
	}
}

func BenchmarkSumAny(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = SumAny(anys)
	}
}

// []int から []any を作る。要素を1つずつ入れ直す必要がある
func BenchmarkBuildAny(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out := make([]any, 0, n)
		for _, x := range ints {
			out = append(out, x)
		}
		anys = out
	}
}
