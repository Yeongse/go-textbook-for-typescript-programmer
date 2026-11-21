package main

import "fmt"

func safeDiv(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil { // panic の値を受け取り、panic を止める
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil // b が 0 だと、ここで panic が起きる
}

func main() {
	fmt.Println(safeDiv(10, 2))
	fmt.Println(safeDiv(1, 0))
	fmt.Println("プログラムは続く")
}
