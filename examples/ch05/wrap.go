package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func readSettings(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err) // %w で包む
	}
	return b, nil
}

func start() error {
	if _, err := readSettings("no-such-file.json"); err != nil {
		return fmt.Errorf("start server: %w", err)
	}
	return nil
}

func main() {
	err := start()
	fmt.Println(err)

	fmt.Println(err == fs.ErrNotExist)          // 包まれているので等しくない
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // 中をたどって探す

	for e := err; e != nil; e = errors.Unwrap(e) { // 1枚ずつはがす
		fmt.Printf("%T\n", e)
	}
}
