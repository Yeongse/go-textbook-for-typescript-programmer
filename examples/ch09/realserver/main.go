package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello")
	})

	srv := &http.Server{
		Addr:              ":18080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,  // ヘッダーを読み終えるまでの上限
		ReadTimeout:       10 * time.Second, // リクエスト全体を読み終えるまでの上限
		WriteTimeout:      30 * time.Second, // 応答を書き終えるまでの上限
		IdleTimeout:       60 * time.Second, // 次のリクエストを待つ上限
	}

	// Ctrl+C（SIGINT）か SIGTERM を受けたら、ctx が取り消される
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Println("listening on", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("server error:", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done() // 終了の合図を待つ
	fmt.Println("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Println("shutdown:", err)
	}
	fmt.Println("bye")
}
