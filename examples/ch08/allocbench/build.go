package allocbench

import (
	"bytes"
	"strings"
	"sync"
)

// += でつなぐ。つなぐたびに、新しい文字列を確保する
func JoinPlus(words []string) string {
	s := ""
	for _, w := range words {
		s += w
	}
	return s
}

// strings.Builder でつなぐ
func JoinBuilder(words []string) string {
	var b strings.Builder
	for _, w := range words {
		b.WriteString(w)
	}
	return b.String()
}

// 必要な大きさを先に確保する
func JoinGrow(words []string) string {
	n := 0
	for _, w := range words {
		n += len(w)
	}
	var b strings.Builder
	b.Grow(n)
	for _, w := range words {
		b.WriteString(w)
	}
	return b.String()
}

// 呼ばれるたびにバッファを作る
func RenderNew(name string) int {
	buf := new(bytes.Buffer)
	buf.Grow(4096)
	buf.WriteString("hello, ")
	buf.WriteString(name)
	return use(buf)
}

var pool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// 使い終わったバッファをpoolに戻し、次の呼び出しで使い回す
func RenderPool(name string) int {
	buf := pool.Get().(*bytes.Buffer)
	buf.Reset()
	defer pool.Put(buf)
	buf.Grow(4096)
	buf.WriteString("hello, ")
	buf.WriteString(name)
	return use(buf)
}

//go:noinline
func use(buf *bytes.Buffer) int {
	keep = buf
	return buf.Len()
}

var keep *bytes.Buffer
