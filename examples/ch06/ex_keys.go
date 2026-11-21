package main

import (
	"cmp"
	"fmt"
	"slices"
)

func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func main() {
	fmt.Println(SortedKeys(map[string]int{"go": 1, "ts": 2, "c": 3}))
	fmt.Println(SortedKeys(map[int]bool{3: true, 1: false}))
}
