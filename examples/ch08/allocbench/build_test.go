package allocbench

import "testing"

var (
	words = make([]string, 1000)
	out   string
	n     int
)

func init() {
	for i := range words {
		words[i] = "gopher"
	}
}

func BenchmarkJoinPlus(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out = JoinPlus(words)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out = JoinBuilder(words)
	}
}

func BenchmarkJoinGrow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out = JoinGrow(words)
	}
}

func BenchmarkRenderNew(b *testing.B) {
	for i := 0; i < b.N; i++ {
		n = RenderNew("gopher")
	}
}

func BenchmarkRenderPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		n = RenderPool("gopher")
	}
}
