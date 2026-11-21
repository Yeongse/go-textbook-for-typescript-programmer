package racetest

// Hits は、ページごとの閲覧数を数える。
type Hits struct {
	counts map[string]int
}

func NewHits() *Hits {
	return &Hits{counts: map[string]int{}}
}

func (h *Hits) Add(page string) {
	h.counts[page]++ // 鍵をかけていない
}

func (h *Hits) Get(page string) int {
	return h.counts[page]
}
