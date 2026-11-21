package main

import "fmt"

type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return e.Field + " is required"
}

// 戻り値の型を error にし、問題がなければ nil そのものを返す
func validate(name string) error {
	if name == "" {
		return &ValidationError{Field: "name"}
	}
	return nil
}

func main() {
	fmt.Println(validate("alice") == nil)
	fmt.Println(validate(""))
}
