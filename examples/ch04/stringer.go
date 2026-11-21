package main

import "fmt"

type Money int64

// fmt.Stringer（String() string を持つ型）を満たす
func (m Money) String() string {
	return fmt.Sprintf("%d円", int64(m))
}

func main() {
	price := Money(1200)
	fmt.Println(price)                    // String が使われる
	fmt.Printf("%v / %d\n", price, price) // %d は数値として表示する
}
