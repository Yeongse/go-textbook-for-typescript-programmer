package main

import "fmt"

func twoSum(nums []int, target int) []int {
	index := map[int]int{} // 値 → 添字
	for i, n := range nums {
		if j, ok := index[target-n]; ok {
			return []int{j, i}
		}
		index[n] = i
	}
	return nil
}

func main() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
	fmt.Println(twoSum([]int{3, 2, 4}, 6))
}
