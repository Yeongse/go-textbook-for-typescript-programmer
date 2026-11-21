package allocbench

type Point struct {
	X, Y, Z int
}

// 値で返す。呼び出し元の変数にコピーされる
//
//go:noinline
func NewValue(x int) Point {
	return Point{x, x, x}
}

// ポインタで返す。Point はヒープに置かれる
//
//go:noinline
func NewPointer(x int) *Point {
	return &Point{x, x, x}
}
