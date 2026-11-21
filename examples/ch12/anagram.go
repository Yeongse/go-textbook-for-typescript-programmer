package main

import "fmt"

func groupAnagrams(words []string) [][]string {
	groups := map[[26]int][]string{} // 配列は、mapのキーにできる
	var order [][26]int              // キーが現れた順を覚えておく
	for _, w := range words {
		var key [26]int
		for i := 0; i < len(w); i++ {
			key[w[i]-'a']++
		}
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], w)
	}

	out := make([][]string, 0, len(groups))
	for _, key := range order {
		out = append(out, groups[key])
	}
	return out
}

func main() {
	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}))
}
