package main

import (
	"errors"
	"fmt"
)

// Error() string を持つ型は、どれも error として扱える
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Reason
}

func validate(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Reason: "must not be negative"}
	}
	return nil
}

func register(age int) error {
	if err := validate(age); err != nil {
		return fmt.Errorf("register: %w", err)
	}
	return nil
}

func main() {
	err := register(-1)
	fmt.Println(err)

	var ve *ValidationError
	if errors.As(err, &ve) { // 鎖の中から *ValidationError を探して取り出す
		fmt.Println("入力エラー:", ve.Field)
	}
}
