package main

import "fmt"

func try(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	fn()
	return nil
}

func main() {
	fmt.Println(try(func() { fmt.Println("問題のない処理") }))

	fmt.Println(try(func() {
		var m map[string]int
		m["x"] = 1
	}))

	fmt.Println(try(func() {
		xs := []int{1, 2}
		i := 5
		fmt.Println(xs[i])
	}))
}
