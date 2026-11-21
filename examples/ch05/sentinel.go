package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func findUser(id int) (string, error) {
	if id != 1 {
		return "", fmt.Errorf("find user %d: %w", id, ErrNotFound)
	}
	return "alice", nil
}

func handle(id int) {
	name, err := findUser(id)
	switch {
	case errors.Is(err, ErrNotFound):
		fmt.Println("404:", err) // 見つからないのは、呼ぶ側が対処できる失敗
	case err != nil:
		fmt.Println("500:", err) // それ以外は想定外
	default:
		fmt.Println("200:", name)
	}
}

func main() {
	handle(1)
	handle(2)
}
