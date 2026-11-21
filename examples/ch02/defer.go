package main

import "fmt"

func main() {
	fmt.Println("start")
	defer fmt.Println("deferred A")
	defer fmt.Println("deferred B")
	defer fmt.Println("deferred C")
	fmt.Println("end")
}
