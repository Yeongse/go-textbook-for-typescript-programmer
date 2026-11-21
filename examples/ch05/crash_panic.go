package main

import "fmt"

func risky() {
	defer fmt.Println("risky の defer")
	panic("想定外の状態")
}

func main() {
	defer fmt.Println("main の defer")
	fmt.Println("開始")
	risky()
	fmt.Println("ここには来ない")
}
