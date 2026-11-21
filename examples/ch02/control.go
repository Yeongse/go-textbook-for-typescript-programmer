package main

import "fmt"

func classify(n int) string {
	switch { // 条件なしの switch は if-else の連なり
	case n < 0:
		return "negative"
	case n == 0:
		return "zero"
	default:
		return "positive"
	}
}

func main() {
	// 1. 初期化; 条件; 後処理
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 2. 条件だけ（while にあたる）
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println(n)

	// 3. 整数の range（Go 1.22 以降）
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// if は条件の前に短い文を書ける。v は if-else の中だけで有効
	if v := n % 10; v > 5 {
		fmt.Println("big", v)
	} else {
		fmt.Println("small", v)
	}

	fmt.Println(classify(-5), classify(0), classify(7))

	day := "sat"
	switch day { // break は不要。次の case に落ちない
	case "sat", "sun":
		fmt.Println("weekend")
	default:
		fmt.Println("weekday")
	}
}
