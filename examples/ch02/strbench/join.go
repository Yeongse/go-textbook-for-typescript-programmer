package strbench

import "strings"

// += でつなぐ。毎回、新しい文字列を作って全体をコピーする
func Concat(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += "x"
	}
	return s
}

// strings.Builder でつなぐ。内部のバイト列に書き足していく
func Build(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("x")
	}
	return b.String()
}
