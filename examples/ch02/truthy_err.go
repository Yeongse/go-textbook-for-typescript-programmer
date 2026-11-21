package main

import "fmt"

func main() {
	n := 1
	s := ""
	if n {
		fmt.Println("n is truthy")
	}
	if !s {
		fmt.Println("s is empty")
	}
}
