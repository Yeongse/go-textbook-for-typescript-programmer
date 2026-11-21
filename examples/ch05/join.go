package main

import (
	"errors"
	"fmt"
)

var ErrNegative = errors.New("age must not be negative")

func validate(name string, age int) error {
	var errs []error
	if name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if age < 0 {
		errs = append(errs, ErrNegative)
	}
	return errors.Join(errs...) // 1つもなければ nil になる
}

func main() {
	fmt.Println(validate("alice", 30) == nil)

	err := validate("", -1)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNegative))
}
