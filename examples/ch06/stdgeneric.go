package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type User struct {
	Name string
	Age  int
}

func main() {
	users := []User{{"carol", 41}, {"alice", 30}, {"bob", 25}}

	slices.SortFunc(users, func(a, b User) int { return cmp.Compare(a.Age, b.Age) })
	fmt.Println(users)

	i := slices.IndexFunc(users, func(u User) bool { return u.Name == "alice" })
	fmt.Println(i)

	ages := map[string]int{"alice": 30, "bob": 25}
	fmt.Println(slices.Sorted(maps.Keys(ages)))

	fmt.Println(min(3, 1, 2), max(2.5, 1))
}
