package main

import "fmt"

type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

// 悪い例：*MyErr 型の変数を、error として返している
func check(fail bool) error {
	var e *MyErr // nil のポインタ
	if fail {
		e = &MyErr{}
	}
	return e
}

// 良い例：失敗していないときは、nil そのものを返す
func checkFixed(fail bool) error {
	if fail {
		return &MyErr{}
	}
	return nil
}

func main() {
	err := check(false)
	fmt.Println(err == nil) // 失敗していないのに false になる
	fmt.Printf("%T\n", err)

	err = checkFixed(false)
	fmt.Println(err == nil)
	fmt.Printf("%T\n", err)
}
