package main

import (
	"fmt"
	"time"
)

func main() {
	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("goroutine: 終わった")
	}()
	fmt.Println("main: 終わる") // main が戻ると、プログラム全体が終わる
}
