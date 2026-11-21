package strbench

import "testing"

var sink string

func BenchmarkConcat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = Concat(10000)
	}
}

func BenchmarkBuild(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = Build(10000)
	}
}
