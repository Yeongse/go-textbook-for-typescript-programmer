package main

import "fmt"

// 同じ文字を含まない、いちばん長い部分文字列の長さ
func longest(s string) int {
	last := map[byte]int{} // 文字 → 最後に現れた位置
	best, left := 0, 0
	for right := 0; right < len(s); right++ {
		c := s[right]
		if i, ok := last[c]; ok && i >= left {
			left = i + 1 // 窓の中に同じ文字があった。その次まで左端を進める
		}
		last[c] = right
		best = max(best, right-left+1)
	}
	return best
}

func main() {
	fmt.Println(longest("abcabcbb"), longest("bbbbb"), longest("pwwkew"), longest(""))
}
