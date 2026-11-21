package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

func main() {
	// slice
	nums := []int{5, 2, 8}
	nums = append(nums, 1)
	slices.Sort(nums)
	fmt.Println(nums, len(nums), nums[len(nums)-1])
	fmt.Println(slices.Max(nums), slices.Contains(nums, 8), slices.Index(nums, 8))

	// 2次元のslice。行ごとにmakeする
	grid := make([][]int, 2)
	for i := range grid {
		grid[i] = make([]int, 3)
	}
	grid[1][2] = 7
	fmt.Println(grid)

	// 集合と、出現回数
	seen := map[int]bool{}
	seen[3] = true
	fmt.Println(seen[3], seen[4])

	count := map[rune]int{}
	for _, r := range "hello" {
		count[r]++
	}
	fmt.Println(count['l'])

	// 文字列。書き換えるときは []byte にする
	s := "hello"
	b := []byte(s)
	slices.Reverse(b)
	fmt.Println(string(b), s[1:3], strings.Split("a,b,c", ","), strconv.Itoa(42)+"!")
	fmt.Println(s[0], string(s[0]), s[0]-'a') // 添字で得られるのはバイト

	// 数
	fmt.Println(min(3, 1), max(3, 1), 7/2, 7%2, math.MaxInt)

	// 条件を指定して並べ替える
	words := []string{"ccc", "a", "bb"}
	slices.SortFunc(words, func(x, y string) int { return cmp.Compare(len(x), len(y)) })
	fmt.Println(words)
}
