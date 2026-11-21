package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	// idが文字列になっているJSON
	text := `{"id": "abc", "name": "alice"}`

	var user User
	err := json.Unmarshal([]byte(text), &user) // 型が合わなければエラー
	fmt.Println(err)

	err = json.Unmarshal([]byte(`{"id": 7, "name": "alice"}`), &user)
	fmt.Println(user, err)
}
