package main

import (
	"fmt"
	"slices"
)

func main() {
	xs := []int{3, 1, 2}

	doubled := make([]int, 0, len(xs)) // 容量を先に確保
	for _, x := range xs {
		doubled = append(doubled, x*2)
	}

	var evens []int
	for _, x := range xs {
		if x%2 == 0 {
			evens = append(evens, x)
		}
	}

	sorted := slices.Clone(xs)
	slices.Sort(sorted)

	fmt.Println(doubled, evens, sorted)
	fmt.Println(slices.Contains(xs, 2), slices.Index(xs, 2))
	fmt.Println(slices.Max(xs))
}
