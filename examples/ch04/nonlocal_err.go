package main

import "fmt"

// int は自分のパッケージで定義した型ではない
func (n int) Double() int {
	return n * 2
}

func main() {
	n := 3
	fmt.Println(n.Double())
}
