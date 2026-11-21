package main

import "fmt"

var ready = setup() // 1. パッケージの変数を初期化する

func setup() string {
	fmt.Println("1. 変数の初期化")
	return "ok"
}

func init() { // 2. init 関数を実行する
	fmt.Println("2. init")
}

func main() { // 3. main 関数を実行する
	fmt.Println("3. main:", ready)
}
