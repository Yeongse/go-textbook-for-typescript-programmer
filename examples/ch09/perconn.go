package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

func main() {
	// 応答に100ミリ秒かかるサーバー
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		fmt.Fprint(w, "ok")
	}))
	defer srv.Close()

	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ { // 同時に50件のリクエストを送る
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := http.Get(srv.URL)
			if err != nil {
				fmt.Println(err)
				return
			}
			res.Body.Close()
		}()
	}
	wg.Wait()

	fmt.Println("50件にかかった時間:", time.Since(start).Round(100*time.Millisecond))
}
