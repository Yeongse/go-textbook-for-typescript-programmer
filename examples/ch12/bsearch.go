package main

import (
	"fmt"
	"slices"
	"sort"
)

// target以上になる、最初の位置を返す。なければ len(nums)
func lowerBound(nums []int, target int) int {
	lo, hi := 0, len(nums) // 答えは [lo, hi] のどこかにある
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] < target {
			lo = mid + 1 // midは答えより左
		} else {
			hi = mid // midが答えか、答えはもっと左
		}
	}
	return lo
}

func main() {
	nums := []int{1, 3, 3, 5, 8}
	fmt.Println(lowerBound(nums, 3), lowerBound(nums, 4), lowerBound(nums, 9))

	// 標準ライブラリ
	fmt.Println(slices.BinarySearch(nums, 5))
	fmt.Println(slices.BinarySearch(nums, 4))

	// 「条件を満たす最小の値」を探す。sort.Searchは、falseからtrueに変わる境目を返す
	// 例：2乗が50以上になる最小の整数
	fmt.Println(sort.Search(100, func(x int) bool { return x*x >= 50 }))
}
