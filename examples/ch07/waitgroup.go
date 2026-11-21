package main

import (
	"fmt"
	"sync"
	"time"
)

func fetchUser(id int) string {
	time.Sleep(time.Duration(id) * 100 * time.Millisecond)
	return fmt.Sprintf("user%d", id)
}

func main() {
	start := time.Now()
	ids := []int{1, 2, 3}
	users := make([]string, len(ids))

	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1) // 待つ相手を1つ増やす
		go func() {
			defer wg.Done()          // 終わったら1つ減らす
			users[i] = fetchUser(id) // goroutineごとに別の要素へ書く
		}()
	}
	wg.Wait() // 0になるまで待つ

	fmt.Println(users)
	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
