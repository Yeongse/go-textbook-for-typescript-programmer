package exbench

import (
	"fmt"
	"strconv"
)

type Row struct {
	ID    int
	Name  string
	Price int
}

// 直す前
func FormatSlow(rows []Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, fmt.Sprintf("%d,%s,%d", r.ID, r.Name, r.Price))
	}
	return out
}

// 直した後
func FormatFast(rows []Row) []string {
	out := make([]string, 0, len(rows)) // 件数ぶんを先に確保する
	buf := make([]byte, 0, 64)          // 作業用のバッファを使い回す
	for _, r := range rows {
		buf = buf[:0]
		buf = strconv.AppendInt(buf, int64(r.ID), 10)
		buf = append(buf, ',')
		buf = append(buf, r.Name...)
		buf = append(buf, ',')
		buf = strconv.AppendInt(buf, int64(r.Price), 10)
		out = append(out, string(buf))
	}
	return out
}
