package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"
)

func getWithRetry(ctx context.Context, client *http.Client, url string, attempts int) (string, error) {
	wait := 50 * time.Millisecond
	var lastErr error
	for i := 1; i <= attempts; i++ {
		body, retry, err := getOnce(ctx, client, url)
		if err == nil {
			return body, nil
		}
		fmt.Printf("%d回目: %v\n", i, err)
		if !retry {
			return "", err
		}
		lastErr = err

		select { // 次の試行まで待つ。そのあいだに取り消されたらやめる
		case <-time.After(wait):
			wait *= 2
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", fmt.Errorf("gave up after %d attempts: %w", attempts, lastErr)
}

// 戻り値の2つ目は、もう一度試す価値があるかどうか
func getOnce(ctx context.Context, client *http.Client, url string) (string, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", false, err
	}
	res, err := client.Do(req)
	if err != nil {
		return "", true, err
	}
	defer res.Body.Close()

	if res.StatusCode >= 500 {
		return "", true, fmt.Errorf("status %d", res.StatusCode)
	}
	if res.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("status %d", res.StatusCode) // 4xxは繰り返しても変わらない
	}
	body, err := io.ReadAll(res.Body)
	return string(body), err != nil, err
}

func main() {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) <= 2 { // 最初の2回は失敗する
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	client := &http.Client{Timeout: time.Second}
	fmt.Println(getWithRetry(context.Background(), client, srv.URL, 5))
}
