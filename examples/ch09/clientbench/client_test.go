package clientbench

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

var srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}))

func get(b *testing.B, c *http.Client) {
	res, err := c.Get(srv.URL)
	if err != nil {
		b.Fatal(err)
	}
	io.Copy(io.Discard, res.Body) // 本文を最後まで読む
	res.Body.Close()
}

// 1つのClientを使い回す
func BenchmarkShared(b *testing.B) {
	client := &http.Client{}
	for i := 0; i < b.N; i++ {
		get(b, client)
	}
}

// リクエストのたびに、ClientとTransportを作る
func BenchmarkNewEachTime(b *testing.B) {
	for i := 0; i < b.N; i++ {
		tr := &http.Transport{}
		get(b, &http.Client{Transport: tr})
		tr.CloseIdleConnections()
	}
}
