package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	// メソッドとパスの組に、処理する関数を結びつける
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello")
	})

	// {id} の部分は r.PathValue で取り出す
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "user %s\n", r.PathValue("id"))
	})

	return mux
}

func main() {
	mux := newMux()
	call(mux, "GET", "/hello")
	call(mux, "GET", "/users/42")
	call(mux, "GET", "/nope")
	call(mux, "POST", "/hello")
}

// ネットワークを通さず、Handlerを直接呼んで結果を表示する
func call(h http.Handler, method, path string) {
	req := httptest.NewRequest(method, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	fmt.Printf("%s %s → %d %s\n", method, path, rec.Code, strings.TrimSpace(rec.Body.String()))
}
