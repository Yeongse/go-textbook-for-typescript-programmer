package billing

import "example.com/shop/order/internal/tax" // order の外から internal を使おうとする

func Tax(amount int64) int64 {
	return tax.Of(amount)
}
