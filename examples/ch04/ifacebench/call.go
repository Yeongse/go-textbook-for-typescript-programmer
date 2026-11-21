package ifacebench

type Adder interface {
	Add(n int) int
}

type impl struct {
	base int
}

//go:noinline
func (i impl) Add(n int) int { return i.base + n }

type Point struct {
	X, Y, Z int
}
