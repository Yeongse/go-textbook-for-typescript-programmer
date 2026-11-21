package main

import "fmt"

// nums から k個を選ぶ組み合わせを、すべて返す（バグあり）
func combinations(nums []int, k int) [][]int {
	var out [][]int
	var path []int
	var walk func(start int)
	walk = func(start int) {
		if len(path) == k {
			out = append(out, path) // pathをそのまま入れている
			return
		}
		for i := start; i < len(nums); i++ {
			path = append(path, nums[i])
			walk(i + 1)
			path = path[:len(path)-1]
		}
	}
	walk(0)
	return out
}

func main() {
	fmt.Println(combinations([]int{1, 2, 3, 4}, 3))
}
