package main

import "fmt"

func main() {
	var p *int
	fmt.Println("before")
	fmt.Println(*p) // nil の先を読もうとする
}
