package main

import (
	"fmt"
	"runtime"
)

var sink []byte

func main() {
	live := make([][]byte, 0, 200)
	for i := 0; i < 200; i++ {
		live = append(live, make([]byte, 100<<10)) // 生き残る20MB
	}
	for i := 0; i < 50_000; i++ {
		sink = make([]byte, 10<<10) // すぐ不要になる10KB
	}
	fmt.Println(len(live))
	runtime.KeepAlive(live)
}
