package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("handler: 処理を始めた")
		time.Sleep(200 * time.Millisecond)
		fmt.Fprint(w, "done")
		fmt.Println("handler: 処理を終えた")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Handler: mux}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	// 時間のかかるリクエストを1つ送っておく
	got := make(chan string, 1)
	go func() {
		res, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			got <- err.Error()
			return
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		got <- fmt.Sprint(res.StatusCode, " ", strings.TrimSpace(string(body)))
	}()
	time.Sleep(50 * time.Millisecond)

	fmt.Println("main: Shutdownを呼ぶ")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil { // 新しい接続を断り、処理中のリクエストを待つ
		log.Fatal(err)
	}
	fmt.Println("main: Shutdownが戻った")

	fmt.Println("client:", <-got)
	fmt.Println("Serveの戻り値:", <-serveErr)
}
