package main

import "fmt"

type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return e.Field + " is required"
}

func validate(name string) *ValidationError {
	if name == "" {
		return &ValidationError{Field: "name"}
	}
	return nil
}

func main() {
	var err error = validate("alice") // 問題のない入力
	if err != nil {
		fmt.Println("エラーとして扱われた")
	}
}
