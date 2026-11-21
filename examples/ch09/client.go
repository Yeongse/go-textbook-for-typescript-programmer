package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func fetchUser(ctx context.Context, client *http.Client, url string) (User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return User{}, fmt.Errorf("new request: %w", err)
	}

	res, err := client.Do(req)
	if err != nil {
		return User{}, fmt.Errorf("do request: %w", err)
	}
	defer res.Body.Close() // 本文は必ず閉じる

	if res.StatusCode != http.StatusOK { // 404や500は、errにはならない
		return User{}, fmt.Errorf("unexpected status %d", res.StatusCode)
	}

	var u User
	if err := json.NewDecoder(res.Body).Decode(&u); err != nil {
		return User{}, fmt.Errorf("decode: %w", err)
	}
	return u, nil
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/1", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id": 1, "name": "alice"}`)
	})
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	})
	srv := httptest.NewServer(mux) // 空いているポートで、試験用のサーバーを立てる
	defer srv.Close()

	client := &http.Client{Timeout: 100 * time.Millisecond} // 全体で100ミリ秒まで
	ctx := context.Background()

	fmt.Println(fetchUser(ctx, client, srv.URL+"/users/1"))

	_, err := fetchUser(ctx, client, srv.URL+"/users/2")
	fmt.Println(err)

	_, err = fetchUser(ctx, client, srv.URL+"/slow")
	fmt.Println("時間切れ:", errors.Is(err, context.DeadlineExceeded))
}
