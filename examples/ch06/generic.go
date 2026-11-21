package main

import "fmt"

// [T, U any] が型パラメータ。呼ぶときに具体的な型が決まる
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func main() {
	fmt.Println(Map([]int{1, 2, 3}, func(n int) int { return n * 2 }))
	fmt.Println(Map([]string{"a", "bb"}, func(s string) int { return len(s) }))
	fmt.Println(Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 }))

	lens := Map[string, int]([]string{"go"}, func(s string) int { return len(s) }) // 型を明示してもよい
	fmt.Println(lens)
}
