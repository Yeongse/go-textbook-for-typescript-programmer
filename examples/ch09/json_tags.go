package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Item struct {
	ID        int       `json:"id"` // JSONでのキーを指定する
	Name      string    `json:"name"`
	Note      string    `json:"note,omitempty"` // ゼロ値なら出力しない
	Secret    string    `json:"-"`              // 出力しない
	CreatedAt time.Time `json:"created_at"`
	stock     int       // 小文字で始まるフィールドは対象外
}

func main() {
	item := Item{
		ID:        1,
		Name:      "pen",
		Secret:    "xyz",
		CreatedAt: time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
		stock:     10,
	}
	b, err := json.MarshalIndent(item, "", "  ")
	fmt.Println(string(b), err)

	// 足りないキーはゼロ値のまま、知らないキーは無視される
	var got Item
	err = json.Unmarshal([]byte(`{"id": 2, "color": "red"}`), &got)
	fmt.Printf("%+v %v\n", got, err)
}
