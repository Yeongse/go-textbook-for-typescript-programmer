package main

import (
	"fmt"
	"strings"
)

func main() {
	name, age := "gopher", 15

	s := fmt.Sprintf("%s is %d years old", name, age)
	fmt.Println(s)

	fmt.Println(strings.ToUpper(name), strings.Contains(s, "15"))
	fmt.Println(strings.Split("a,b,c", ","))

	raw := `バッククォートの中では \n も
改行もそのまま`
	fmt.Println(raw)

	fmt.Printf("%v|%5d|%.2f|%q|%T\n", age, age, 3.14159, name, age)
}
