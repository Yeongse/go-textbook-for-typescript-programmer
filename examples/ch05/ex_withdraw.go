package main

import (
	"errors"
	"fmt"
)

var ErrInsufficient = errors.New("insufficient funds")

type LimitError struct {
	Limit, Amount int64
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("amount %d exceeds limit %d", e.Amount, e.Limit)
}

type Account struct {
	balance int64
}

func (a *Account) Withdraw(amount int64) error {
	const limit = 1000
	if amount > limit {
		return &LimitError{Limit: limit, Amount: amount}
	}
	if amount > a.balance {
		return fmt.Errorf("withdraw %d from %d: %w", amount, a.balance, ErrInsufficient)
	}
	a.balance -= amount
	return nil
}

func main() {
	a := &Account{balance: 500}
	for _, amount := range []int64{300, 300, 5000} {
		err := a.Withdraw(amount)
		var le *LimitError
		switch {
		case err == nil:
			fmt.Println("出金した:", amount)
		case errors.Is(err, ErrInsufficient):
			fmt.Println("残高不足:", err)
		case errors.As(err, &le):
			fmt.Println("上限超過: 上限は", le.Limit)
		default:
			fmt.Println("想定外:", err)
		}
	}
}
