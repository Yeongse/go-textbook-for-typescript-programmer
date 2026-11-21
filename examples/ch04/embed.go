package main

import "fmt"

type Entity struct {
	ID string
}

func (e Entity) Describe() string {
	return "id=" + e.ID
}

type User struct {
	Entity // 型名だけを書く。Entity を埋め込む
	Name   string
}

func show(e Entity) {
	fmt.Println(e.Describe())
}

func main() {
	u := User{Entity: Entity{ID: "u1"}, Name: "alice"}

	fmt.Println(u.ID, u.Describe()) // Entity のフィールドとメソッドを直接使える
	fmt.Println(u.Entity.ID)        // 中の Entity はフィールドとして残っている

	show(u.Entity) // User は Entity ではない。中の Entity を渡す
}
