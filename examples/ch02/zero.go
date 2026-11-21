package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	var i int
	var f float64
	var s string
	var b bool
	var p *int
	var xs []int
	var m map[string]int
	var u User

	fmt.Printf("%v %v %q %v\n", i, f, s, b)
	fmt.Println(p == nil, xs == nil, m == nil)
	fmt.Printf("%+v\n", u)
}
