package main

import (
	"fmt"

	"example.com/shop/order"
)

func main() {
	o := order.Order{Subtotal: 1000}
	fmt.Println(o.Total())
}
