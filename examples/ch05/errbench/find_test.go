package errbench

import "testing"

var sink error

func BenchmarkNoError(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = findSentinel(1)
	}
}

func BenchmarkSentinel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = findSentinel(-1)
	}
}

func BenchmarkWrapped(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = findWrapped(-1)
	}
}

func BenchmarkPanicRecover(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = findRecover(-1)
	}
}
