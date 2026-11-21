package prealloc

// 容量を指定しない。足りなくなるたびに配列を作り直す
func Grow(n int) []int {
	var s []int
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}

// 最初に容量を確保する。配列の確保は1回で済む
func Prealloc(n int) []int {
	s := make([]int, 0, n)
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}

func MapGrow(n int) map[int]int {
	m := map[int]int{}
	for i := 0; i < n; i++ {
		m[i] = i
	}
	return m
}

func MapPrealloc(n int) map[int]int {
	m := make(map[int]int, n) // 入れる数の見込みを伝える
	for i := 0; i < n; i++ {
		m[i] = i
	}
	return m
}
