package main

import "fmt"

func main() {
	x := 1
	if true {
		x := 2 // := は「新しい変数」。外側の x を隠す
		x++
		_ = x
	}
	fmt.Println(x)

	y := 1
	if true {
		y = 2 // = は「代入」。外側の y を書き換える
	}
	fmt.Println(y)
}
