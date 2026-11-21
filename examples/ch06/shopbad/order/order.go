// Package order は注文を扱う。
package order

import "example.com/shop/order/internal/tax"

type Order struct {
	Subtotal int64
}

// Total は税込みの合計を返す。
func (o Order) Total() int64 {
	return o.Subtotal + tax.Of(o.Subtotal)
}
