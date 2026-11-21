package main

import (
	"fmt"

	"example.com/initpkg/a"
)

func init() { fmt.Println("main の init") }

func main() {
	fmt.Println("main:", a.Name())
}
