package main

import "fmt"

func dedupe(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] { // ないキーは false
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func main() {
	fmt.Println(dedupe([]string{"go", "ts", "go", "rust", "ts"}))
}
