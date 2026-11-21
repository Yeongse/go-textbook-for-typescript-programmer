package main

import "fmt"

func GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	out := map[K][]T{}
	for _, x := range xs {
		k := key(x)
		out[k] = append(out[k], x) // ないキーは nil の slice。そのまま append できる
	}
	return out
}

func main() {
	words := []string{"go", "ts", "rust", "java", "c"}
	fmt.Println(GroupBy(words, func(s string) int { return len(s) }))

	nums := []int{1, 2, 3, 4, 5}
	fmt.Println(GroupBy(nums, func(n int) bool { return n%2 == 0 }))
}
