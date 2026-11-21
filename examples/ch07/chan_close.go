package main

import "fmt"

// 受け取り専用のchannelを返す
func produce(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch) // もう送らない、と知らせる
		for i := 1; i <= n; i++ {
			ch <- i
		}
	}()
	return ch
}

func main() {
	for v := range produce(3) { // closeされるまで受け取り続ける
		fmt.Println(v)
	}

	ch := make(chan int, 1)
	ch <- 7
	close(ch)

	v, ok := <-ch
	fmt.Println(v, ok) // 残っている値は受け取れる
	v, ok = <-ch
	fmt.Println(v, ok) // 空でcloseずみなら、ゼロ値とfalse
}
