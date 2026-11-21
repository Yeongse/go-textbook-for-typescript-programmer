package main

import "fmt"

// prereqs の [a, b] は「aを受ける前に、bを終えている必要がある」
// 全部の科目を受けられる順序を返す。循環していて無理なら nil
func order(n int, prereqs [][2]int) []int {
	next := make([][]int, n) // b → bのあとに受けられるようになる科目
	need := make([]int, n)   // まだ終えていない前提の数
	for _, p := range prereqs {
		next[p[1]] = append(next[p[1]], p[0])
		need[p[0]]++
	}

	var queue, out []int
	for c := 0; c < n; c++ {
		if need[c] == 0 {
			queue = append(queue, c) // 前提のない科目から始める
		}
	}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		out = append(out, c)
		for _, d := range next[c] {
			need[d]--
			if need[d] == 0 {
				queue = append(queue, d)
			}
		}
	}
	if len(out) != n {
		return nil // 受けられない科目が残った。循環がある
	}
	return out
}

func main() {
	fmt.Println(order(4, [][2]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}))
	fmt.Println(order(2, [][2]int{{0, 1}, {1, 0}}))
}
