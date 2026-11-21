// 早見表に載せたGoの書き方が、すべてコンパイルでき、動くことを確かめる
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

type User struct {
	Name string
	Age  int
}

func (u User) Greet() string { return "hi, " + u.Name }

type Greeter interface{ Greet() string }

type Status int

const (
	Active Status = iota
	Suspended
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func main() {
	// 変数
	const limit = 10
	x := 1
	var y int
	var p *User
	fmt.Println(limit, x, y, p == nil)

	// 型
	u := User{Name: "alice", Age: 30}
	var g Greeter = u
	nums := []int{1, 2, 3}
	ages := map[string]int{"alice": 30}
	fmt.Println(g.Greet(), nums, ages, Active, Suspended)

	// 制御
	if n := len(nums); n > 2 {
		fmt.Println("many")
	}
	for i, v := range nums {
		fmt.Print(i, v, " ")
	}
	for k, v := range ages {
		fmt.Print(k, v, " ")
	}
	for x < 3 {
		x++
	}
	switch {
	case x > 2:
		fmt.Println("big")
	default:
		fmt.Println("small")
	}

	// 関数とエラー
	q, err := divide(7, 2)
	if err != nil {
		fmt.Println(err)
	}
	add := func(a, b int) int { return a + b }
	fmt.Println(q, add(1, 2))

	// コレクション
	nums = append(nums, 4)
	doubled := Map(nums, func(n int) int { return n * 2 })
	age, ok := ages["bob"]
	delete(ages, "alice")
	fmt.Println(doubled, age, ok, slices.Contains(nums, 3), len(ages))

	// 文字列
	s := fmt.Sprintf("%s is %d", u.Name, u.Age)
	fmt.Println(s, strings.ToUpper(s), strings.Contains(s, "is"), len(s))

	// 並行
	var wg sync.WaitGroup
	results := make([]int, 3)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = i * i
		}()
	}
	wg.Wait()
	ch := make(chan int, 1)
	ch <- 1
	fmt.Println(results, <-ch)
}
