package main

import "fmt"

// 可変長引数。nums は []int として届く
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// 関数を返す関数。c は呼び出しをまたいで生き続ける
func counter() func() int {
	c := 0
	return func() int {
		c++
		return c
	}
}

func main() {
	fmt.Println(sum(), sum(1, 2, 3))

	xs := []int{10, 20}
	fmt.Println(sum(xs...)) // slice を展開して渡す

	next := counter()
	fmt.Println(next(), next(), next())

	double := func(n int) int { return n * 2 } // 関数は値
	fmt.Println(double(21))
}
