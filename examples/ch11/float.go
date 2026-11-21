package main

import "fmt"

func main() {
	a, b := 0.1, 0.2
	fmt.Println(a + b)
	fmt.Println(a+b == 0.3)

	// 金額は、最小の単位（セント、円）の整数で持つ
	var cents int64
	for i := 0; i < 10; i++ {
		cents += 10 // 10セントを10回足す
	}
	fmt.Println(cents, cents == 100)
}
