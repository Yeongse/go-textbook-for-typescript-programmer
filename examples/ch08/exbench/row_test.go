package exbench

import "testing"

var (
	rows = make([]Row, 1000)
	out  []string
)

func init() {
	for i := range rows {
		rows[i] = Row{ID: i, Name: "gopher", Price: i * 100}
	}
}

func BenchmarkFormatSlow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out = FormatSlow(rows)
	}
}

func BenchmarkFormatFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out = FormatFast(rows)
	}
}
