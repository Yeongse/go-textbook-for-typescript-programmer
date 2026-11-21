package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	ages := map[string]int{
		"alice": 30,
		"bob":   25,
	}
	ages["carol"] = 41

	fmt.Println(ages["alice"])
	fmt.Println(ages["nobody"]) // ないキーはゼロ値

	v, ok := ages["nobody"] // 2つ目の戻り値で有無がわかる
	fmt.Println(v, ok)

	delete(ages, "bob")
	fmt.Println(len(ages))
	fmt.Println(slices.Sorted(maps.Keys(ages)))
}
