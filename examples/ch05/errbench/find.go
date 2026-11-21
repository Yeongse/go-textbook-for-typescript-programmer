package errbench

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

// 用意してあるエラーの値をそのまま返す
//
//go:noinline
func findSentinel(id int) error {
	if id < 0 {
		return ErrNotFound
	}
	return nil
}

// 呼ばれるたびに、文脈を足した新しいエラーを作る
//
//go:noinline
func findWrapped(id int) error {
	if id < 0 {
		return fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return nil
}

//go:noinline
func findPanic(id int) {
	if id < 0 {
		panic(ErrNotFound)
	}
}

// panic で失敗を伝え、recover でエラーに戻す
func findRecover(id int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = r.(error)
		}
	}()
	findPanic(id)
	return nil
}
