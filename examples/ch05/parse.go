package main

import (
	"fmt"
	"strconv"
)

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s) // 失敗は2つ目の戻り値でわかる
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: %w", s, err)
	}
	return n, nil
}

func main() {
	for _, s := range []string{"8080", "http"} {
		n, err := parsePort(s)
		if err != nil {
			fmt.Println("失敗:", err)
			continue
		}
		fmt.Println(n)
	}
}
