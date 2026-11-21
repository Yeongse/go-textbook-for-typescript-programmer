package main

import "fmt"

type Item struct {
	Price int
}

func main() {
	items := []Item{{100}, {200}}

	for _, it := range items {
		it.Price *= 2 // it は要素のコピー。元は変わらない
	}
	fmt.Println(items)

	for i := range items {
		items[i].Price *= 2 // 添字で元の要素を書き換える
	}
	fmt.Println(items)
}
