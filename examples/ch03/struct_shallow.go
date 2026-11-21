package main

import "fmt"

type User struct {
	Name string
	Tags []string
}

func main() {
	u := User{Name: "alice", Tags: []string{"admin"}}
	v := u // Name はコピー。Tags はヘッダだけコピー

	v.Name = "bob"
	v.Tags[0] = "guest"

	fmt.Println(u)
	fmt.Println(v)
}
