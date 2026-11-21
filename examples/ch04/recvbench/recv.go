package recvbench

type Small struct {
	X, Y int
}

type Big struct {
	Data [1024]byte // 1KBのデータを抱えている
	N    int
}

//go:noinline
func (s Small) SumValue() int { return s.X + s.Y }

//go:noinline
func (s *Small) SumPointer() int { return s.X + s.Y }

//go:noinline
func (b Big) SumValue() int { return b.N + int(b.Data[0]) }

//go:noinline
func (b *Big) SumPointer() int { return b.N + int(b.Data[0]) }
