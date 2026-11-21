package main

import (
	"fmt"
	"time"
)

func main() {
	go func() {
		time.Sleep(10 * time.Millisecond)
		fmt.Println("goroutine: 終わった")
	}()
	fmt.Println("main: 終わる")
}
