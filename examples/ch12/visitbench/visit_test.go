package visitbench

import "testing"

const n = 1_000_000 // 1000×1000のマス目を想定

var sink int

// 訪れた印を、mapで持つ
func BenchmarkMap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		visited := map[int]bool{}
		for id := 0; id < n; id++ {
			visited[id] = true
		}
		sink = len(visited)
	}
}

// 訪れた印を、sliceで持つ
func BenchmarkSlice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		visited := make([]bool, n)
		for id := 0; id < n; id++ {
			visited[id] = true
		}
		sink = len(visited)
	}
}
