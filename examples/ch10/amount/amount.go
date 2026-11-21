// Package amount は、金額の文字列を扱う。
package amount

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrEmpty = errors.New("empty amount")

// Parse は "1,200" のような文字列を、円の整数に直す。
func Parse(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(s, ",", ""), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse amount %q: %w", s, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("parse amount %q: negative", s)
	}
	return n, nil
}

// Format は 1200 を "1,200" に直す。
func Format(n int64) string {
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Tax は、税額（10%、切り捨て）を返す。
func Tax(n int64) int64 {
	return n / 10
}
