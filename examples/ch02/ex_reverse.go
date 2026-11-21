package main

import "fmt"

func reverse(s string) string {
	rs := []rune(s) // バイトではなく rune の列にしてから逆にする
	for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
		rs[i], rs[j] = rs[j], rs[i]
	}
	return string(rs)
}

func main() {
	fmt.Println(reverse("Go言語"))
}
