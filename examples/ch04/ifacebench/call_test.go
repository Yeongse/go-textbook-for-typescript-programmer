package ifacebench

import "testing"

var (
	sink     int
	sinkAny  any
	direct         = impl{1}
	viaIface Adder = impl{1}
)

// 具体的な型のメソッドを直接呼ぶ
func BenchmarkDirect(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = direct.Add(i)
	}
}

// interface を通して呼ぶ
func BenchmarkInterface(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = viaIface.Add(i)
	}
}

// struct を interface（any）の変数に入れる
func BenchmarkBoxStruct(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkAny = Point{i, i, i}
	}
}

// ポインタを interface（any）の変数に入れる
func BenchmarkBoxPointer(b *testing.B) {
	p := &Point{1, 2, 3}
	for i := 0; i < b.N; i++ {
		sinkAny = p
	}
}
