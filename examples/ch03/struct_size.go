package main

import (
	"fmt"
	"unsafe"
)

type Loose struct {
	A bool
	B int64
	C bool
}

type Tight struct {
	B int64
	A bool
	C bool
}

func main() {
	fmt.Println(unsafe.Sizeof(Loose{}), unsafe.Sizeof(Tight{}))

	var l Loose
	fmt.Println(unsafe.Offsetof(l.A), unsafe.Offsetof(l.B), unsafe.Offsetof(l.C))

	var s []int
	var str string
	var m map[string]int
	var p *int
	fmt.Println(unsafe.Sizeof(s), unsafe.Sizeof(str), unsafe.Sizeof(m), unsafe.Sizeof(p))
}
