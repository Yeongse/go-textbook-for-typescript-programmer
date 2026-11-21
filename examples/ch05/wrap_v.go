package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func main() {
	wrapped := fmt.Errorf("find user: %w", ErrNotFound) // 包む
	flat := fmt.Errorf("find user: %v", ErrNotFound)    // 文字列にして埋め込む

	fmt.Println(wrapped, "/", flat) // 表示は同じ
	fmt.Println(errors.Is(wrapped, ErrNotFound))
	fmt.Println(errors.Is(flat, ErrNotFound)) // 元のエラーとのつながりが切れている
}
