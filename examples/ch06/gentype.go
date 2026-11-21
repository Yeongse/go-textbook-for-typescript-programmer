package main

import "fmt"

// 型パラメータを持つ型
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items = s.items[:last]
	return v, true
}

// map のキーにするので、T は == で比べられる型に限る
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }

func main() {
	var st Stack[string] // 使うときに型を決める
	st.Push("a")
	st.Push("b")
	fmt.Println(st.Pop())

	seen := Set[int]{}
	seen.Add(1)
	seen.Add(1)
	fmt.Println(seen.Has(1), seen.Has(2), len(seen))
}
