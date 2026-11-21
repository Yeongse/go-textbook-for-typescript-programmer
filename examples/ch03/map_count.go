package main

import (
	"fmt"
	"strings"
)

func main() {
	counts := map[string]int{}
	for _, w := range strings.Fields("go ts go go ts") {
		counts[w]++ // ないキーは 0 から始まる
	}
	fmt.Println(counts)

	if n, ok := counts["go"]; ok {
		fmt.Println("go:", n)
	}
}
