package main

import "fmt"

type UserID int
type OrderID int

func find(id UserID) string {
	return fmt.Sprint("user ", id)
}

func main() {
	var uid UserID = 1
	var oid OrderID = 2

	fmt.Println(find(uid))
	fmt.Println(find(oid)) // UserID と OrderID は別の型
}
