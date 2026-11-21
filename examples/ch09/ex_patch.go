package main

import (
	"encoding/json"
	"fmt"
)

type Item struct {
	Name  string
	Price int
}

type Patch struct {
	Name  *string `json:"name"`
	Price *int    `json:"price"`
}

func apply(item Item, body string) (Item, error) {
	var p Patch
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		return item, fmt.Errorf("apply patch: %w", err)
	}
	if p.Name != nil {
		item.Name = *p.Name
	}
	if p.Price != nil {
		item.Price = *p.Price
	}
	return item, nil
}

func main() {
	item := Item{Name: "pen", Price: 120}
	fmt.Println(apply(item, `{"price": 0}`))
	fmt.Println(apply(item, `{"name": "red pen"}`))
	fmt.Println(apply(item, `{}`))
}
