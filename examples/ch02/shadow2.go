package main

import "fmt"

func find(id int) (string, error) {
	return "alice", nil
}

func main() {
	var name string
	if true {
		name, err := find(1) // name も新しい変数になる
		if err != nil {
			return
		}
		fmt.Println("inner:", name)
	}
	fmt.Printf("outer: %q\n", name)
}
