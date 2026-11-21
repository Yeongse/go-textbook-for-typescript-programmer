package main

import (
	"encoding/json"
	"fmt"
)

type Account struct {
	ID      string `json:"id"`
	Balance int64  `json:"balance"`
	memo    string // 小文字で始まるフィールドは JSON に出ない
}

func main() {
	a := Account{ID: "acc-1", Balance: 1200, memo: "internal"}

	b, err := json.Marshal(a)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(b))

	var back Account
	if err := json.Unmarshal([]byte(`{"id":"acc-2","balance":50}`), &back); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%+v\n", back)
}
