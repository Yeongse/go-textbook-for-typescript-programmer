package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type WordCount struct {
	Word  string
	Count int
}

func topWords(text string, n int) []WordCount {
	counts := map[string]int{}
	for _, w := range strings.Fields(strings.ToLower(text)) {
		counts[w]++
	}

	list := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		list = append(list, WordCount{w, c})
	}
	// 回数の多い順。同数なら単語の辞書順（map の順序に頼らない）
	slices.SortFunc(list, func(a, b WordCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Word, b.Word))
	})
	return list[:min(n, len(list))]
}

func main() {
	fmt.Println(topWords("Go is fun and Go is fast and Go is simple", 3))
}
