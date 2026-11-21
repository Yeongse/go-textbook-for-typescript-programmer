package main

import (
	"errors"
	"fmt"
)

func divmod(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, errors.New("division by zero")
	}
	return a / b, a % b, nil
}

func main() {
	q, r, err := divmod(17, 5)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(q, r)

	_, _, err = divmod(1, 0)
	fmt.Println(err)
}
