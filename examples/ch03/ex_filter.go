package main

import "fmt"

// 悪い例：入力と同じ配列に書き込むので、呼び出し元の slice が壊れる
func evensInPlace(xs []int) []int {
	out := xs[:0]
	for _, x := range xs {
		if x%2 == 0 {
			out = append(out, x)
		}
	}
	return out
}

// 良い例：新しい slice に集める
func evens(xs []int) []int {
	var out []int
	for _, x := range xs {
		if x%2 == 0 {
			out = append(out, x)
		}
	}
	return out
}

func main() {
	xs := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(evensInPlace(xs), xs)

	ys := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(evens(ys), ys)
}
