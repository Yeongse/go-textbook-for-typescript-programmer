package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// Handlerを受け取り、前後に処理を足したHandlerを返す
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("開始:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		fmt.Println("終了:", r.Method, r.URL.Path)
	})
}

// 中のHandlerがpanicしても、500を返してサーバーを動かし続ける
func recovering(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				fmt.Println("recover:", v)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) {
		panic("バグ")
	})

	h := logging(recovering(mux)) // 外側から順に通る

	for _, path := range []string{"/ok", "/boom"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		fmt.Println("応答:", rec.Code)
	}
}
