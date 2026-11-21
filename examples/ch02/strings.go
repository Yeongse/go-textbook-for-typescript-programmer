package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "Go言語"

	fmt.Println(len(s))                    // バイト数
	fmt.Println(utf8.RuneCountInString(s)) // 文字（rune）の数
	fmt.Printf("% x\n", s)                 // 中身のバイト列

	for i, r := range s { // i はバイト位置、r は rune
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	fmt.Println(s[2]) // 1バイト（byte）が返る

	rs := []rune(s) // rune の列に変換
	fmt.Println(string(rs[2]))
}
