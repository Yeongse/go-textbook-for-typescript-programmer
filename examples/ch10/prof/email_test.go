package prof

import (
	"fmt"
	"testing"
)

var (
	addrs = make([]string, 1000)
	sink  int
)

func init() {
	for i := range addrs {
		addrs[i] = fmt.Sprintf("user%d@example.com", i)
	}
}

func TestSameResult(t *testing.T) {
	if slow, fast := CountValidSlow(addrs), CountValidFast(addrs); slow != fast {
		t.Errorf("slow = %d, fast = %d", slow, fast)
	}
}

func BenchmarkCountValidSlow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = CountValidSlow(addrs)
	}
}

func BenchmarkCountValidFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = CountValidFast(addrs)
	}
}
