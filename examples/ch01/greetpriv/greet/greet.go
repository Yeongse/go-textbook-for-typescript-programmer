// Package greet はあいさつ文を作る。
package greet

// Hello は name へのあいさつを返す。
// 名前が大文字で始まるので、他のパッケージから使える。
func Hello(name string) string {
	return prefix() + name + "!"
}

// prefix は小文字で始まるので、greet パッケージの中だけで使える。
func prefix() string {
	return "Hello, "
}
