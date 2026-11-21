package main

import (
	"errors"
	"fmt"
)

func describe(v any) string {
	switch x := v.(type) { // 型スイッチ：x は case ごとにその型になる
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case error:
		return "error " + x.Error()
	default:
		return fmt.Sprintf("other %T", x)
	}
}

func main() {
	fmt.Println(describe(nil))
	fmt.Println(describe(42))
	fmt.Println(describe("go"))
	fmt.Println(describe(errors.New("boom")))
	fmt.Println(describe([]int{1, 2}))

	var v any = "hello"
	s, ok := v.(string) // 型アサーション：2つ受け取ると panic しない
	fmt.Println(s, ok)
	n, ok := v.(int)
	fmt.Println(n, ok)
}
