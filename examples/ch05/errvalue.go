package main

import (
	"errors"
	"fmt"
)

// エラーの値を、パッケージの変数として用意しておく
var ErrEmpty = errors.New("empty input")

func first(xs []int) (int, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	return xs[0], nil
}

func main() {
	v, err := first([]int{7, 8})
	fmt.Println(v, err)

	_, err = first(nil)
	fmt.Println(err)             // Error() の結果が表示される
	fmt.Println(err == ErrEmpty) // ふつうの値なので比べられる

	var e error // error のゼロ値は nil
	fmt.Println(e == nil)
}
