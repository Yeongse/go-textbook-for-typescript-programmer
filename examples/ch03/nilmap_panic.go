package main

import "fmt"

func main() {
	var m map[string]int        // nil map
	fmt.Println(m["x"], len(m)) // 読むのは大丈夫
	m["x"] = 1                  // 書くと panic
}
