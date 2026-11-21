package main

import "fmt"

func isValid(s string) bool {
	pairs := map[byte]byte{')': '(', ']': '[', '}': '{'}
	var stack []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		open, isClose := pairs[c]
		if !isClose {
			stack = append(stack, c) // 積む
			continue
		}
		if len(stack) == 0 || stack[len(stack)-1] != open {
			return false
		}
		stack = stack[:len(stack)-1] // 取り出す
	}
	return len(stack) == 0
}

func main() {
	fmt.Println(isValid("()[]{}"), isValid("([{}])"), isValid("(]"), isValid("(("))
}
