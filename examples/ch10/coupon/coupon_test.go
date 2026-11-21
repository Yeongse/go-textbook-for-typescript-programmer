package coupon

import (
	"context"
	"errors"
	"testing"
	"time"
)

// テスト用のStore。mapを引くだけ
type fakeStore map[string]Coupon

func (f fakeStore) Find(_ context.Context, code string) (Coupon, error) {
	c, ok := f[code]
	if !ok {
		return Coupon{}, ErrNotFound
	}
	return c, nil
}

func TestRedeem(t *testing.T) {
	expires := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	store := fakeStore{"SPRING": {Code: "SPRING", ExpiresAt: expires}}

	tests := []struct {
		name string
		code string
		now  time.Time
		want error
	}{
		{"期限の前", "SPRING", expires.Add(-time.Second), nil},
		{"期限ちょうど", "SPRING", expires, ErrExpired},
		{"期限の後", "SPRING", expires.Add(time.Hour), ErrExpired},
		{"存在しない", "WINTER", expires, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(store)
			svc.now = func() time.Time { return tt.now } // 時刻を固定する

			err := svc.Redeem(context.Background(), tt.code)
			if !errors.Is(err, tt.want) {
				t.Errorf("Redeem(%q) = %v, want %v", tt.code, err, tt.want)
			}
		})
	}
}
