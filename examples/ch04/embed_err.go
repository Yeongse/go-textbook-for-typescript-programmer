package main

import "fmt"

type Entity struct {
	ID string
}

type User struct {
	Entity
	Name string
}

func show(e Entity) {
	fmt.Println(e.ID)
}

func main() {
	u := User{Entity: Entity{ID: "u1"}, Name: "alice"}
	show(u)
}
