package main

import "fmt"

type Account struct {
	ID      string
	balance int64 // 小文字で始まる。パッケージの外から触れない
}

// コンストラクタにあたる、ふつうの関数
func NewAccount(id string) *Account {
	return &Account{ID: id}
}

// (a *Account) がレシーバ。this にあたる
func (a *Account) Deposit(amount int64) {
	a.balance += amount
}

func (a *Account) Balance() int64 {
	return a.balance
}

func main() {
	a := NewAccount("acc-1")
	a.Deposit(100)
	fmt.Println(a.ID, a.Balance())
}
