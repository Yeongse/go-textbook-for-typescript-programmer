package racetest

import (
	"sync"
	"testing"
)

func TestHitsConcurrent(t *testing.T) {
	h := NewHits()

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.Add("/top")
		}()
	}
	wg.Wait()

	if got := h.Get("/top"); got != 2 {
		t.Errorf("Get = %d, want 2", got)
	}
}
