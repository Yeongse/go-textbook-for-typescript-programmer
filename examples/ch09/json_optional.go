package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// 一部だけを更新するリクエスト。ポインタにすると「キーがない」をnilで表せる
type Patch struct {
	Name  *string `json:"name"`
	Price *int    `json:"price"`
}

func main() {
	var p Patch
	if err := json.Unmarshal([]byte(`{"price": 0}`), &p); err != nil {
		fmt.Println(err)
	}
	fmt.Println("nameの指定あり:", p.Name != nil)
	fmt.Println("priceの指定あり:", p.Price != nil, *p.Price)

	// 知らないキーをエラーにする
	dec := json.NewDecoder(strings.NewReader(`{"prise": 100}`))
	dec.DisallowUnknownFields()
	fmt.Println(dec.Decode(&p))
}
