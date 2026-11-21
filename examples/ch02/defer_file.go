package main

import (
	"fmt"
	"os"
)

func writeTemp() error {
	f, err := os.CreateTemp("", "demo-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // 後に実行される
	defer f.Close()           // 先に実行される

	_, err = f.WriteString("hello")
	return err // どの return でも defer は必ず走る
}

func main() {
	fmt.Println(writeTemp())
}
