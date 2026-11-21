package main

import (
	"cmp"
	"fmt"
	"slices"
)

func merge(intervals [][2]int) [][2]int {
	if len(intervals) == 0 {
		return nil
	}
	sorted := slices.Clone(intervals) // 引数を書き換えない
	slices.SortFunc(sorted, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })

	out := [][2]int{sorted[0]}
	for _, cur := range sorted[1:] {
		last := &out[len(out)-1] // 最後の区間へのポインタ
		if cur[0] <= last[1] {
			last[1] = max(last[1], cur[1]) // 重なるので、伸ばす
		} else {
			out = append(out, cur)
		}
	}
	return out
}

func main() {
	fmt.Println(merge([][2]int{{8, 10}, {1, 3}, {2, 6}, {15, 18}}))
	fmt.Println(merge([][2]int{{1, 4}, {4, 5}}))
}
