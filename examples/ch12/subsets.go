package main

import (
	"fmt"
	"slices"
)

// nums から k個を選ぶ組み合わせを、すべて返す
func combinations(nums []int, k int) [][]int {
	var out [][]int
	var path []int
	var walk func(start int)
	walk = func(start int) {
		if len(path) == k {
			out = append(out, slices.Clone(path)) // その時点の中身を写して入れる
			return
		}
		for i := start; i < len(nums); i++ {
			path = append(path, nums[i]) // 選ぶ
			walk(i + 1)
			path = path[:len(path)-1] // 選ぶ前に戻す
		}
	}
	walk(0)
	return out
}

func main() {
	fmt.Println(combinations([]int{1, 2, 3, 4}, 3))
}
