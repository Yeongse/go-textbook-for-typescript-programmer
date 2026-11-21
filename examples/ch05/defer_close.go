package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func writeFile(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		// 書き込みは成功したのに、閉じるときに失敗することがある
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	_, err = f.Write(data)
	return err
}

func main() {
	dir, err := os.MkdirTemp("", "demo")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	fmt.Println(writeFile(filepath.Join(dir, "a.txt"), []byte("hello")))
	fmt.Println(writeFile("/no/such/dir/a.txt", []byte("hello")))
}
