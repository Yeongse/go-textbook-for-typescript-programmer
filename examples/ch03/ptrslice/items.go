package ptrslice

type Item struct {
	ID, Price int
}

// 値の slice。Item が1つの配列に連続して並ぶ
func Values(n int) []Item {
	s := make([]Item, n)
	for i := range s {
		s[i] = Item{i, i}
	}
	return s
}

// ポインタの slice。Item を1つずつヒープに置き、その場所を並べる
func Pointers(n int) []*Item {
	s := make([]*Item, n)
	for i := range s {
		s[i] = &Item{i, i}
	}
	return s
}

func SumValues(s []Item) int {
	total := 0
	for i := range s {
		total += s[i].Price
	}
	return total
}

func SumPointers(s []*Item) int {
	total := 0
	for _, p := range s {
		total += p.Price
	}
	return total
}
