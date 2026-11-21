// Package greet はあいさつ文を作る。
package greet

// Hello は name へのあいさつを返す。
func Hello(name string) string {
	return "Hello, " + name + "!"
}

// Bye は name への別れのあいさつを返す。
func Bye(name string) string {
	return "Bye, " + name + "!"
}
