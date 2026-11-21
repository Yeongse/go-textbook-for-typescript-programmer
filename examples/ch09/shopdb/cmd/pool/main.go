package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	_ "example.com/shopdb/fakedb"
)

// 100ミリ秒かかる問い合わせを、同時に6つ投げる
func run(maxOpen int) (time.Duration, int64) {
	db, err := sql.Open("fakedb", fmt.Sprint("pool", maxOpen))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(maxOpen) // 同時に開く接続の上限

	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var n int
			err := db.QueryRowContext(context.Background(), "SELECT sleep(?)", 100).Scan(&n)
			if err != nil {
				log.Print(err)
			}
		}()
	}
	wg.Wait()
	return time.Since(start).Round(100 * time.Millisecond), db.Stats().WaitCount
}

func main() {
	for _, maxOpen := range []int{6, 2, 1} {
		elapsed, waits := run(maxOpen)
		fmt.Printf("接続の上限%d: %v、接続を待った回数%d\n", maxOpen, elapsed, waits)
	}

	// 期限つきで遅い問い合わせを投げる
	db, err := sql.Open("fakedb", "timeout")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	var n int
	err = db.QueryRowContext(ctx, "SELECT sleep(?)", 1000).Scan(&n)
	fmt.Println(err, errors.Is(err, context.DeadlineExceeded))
}
