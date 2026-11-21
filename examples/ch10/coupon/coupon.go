package coupon

import (
	"context"
	"errors"
	"time"
)

type Coupon struct {
	Code      string
	ExpiresAt time.Time
}

var (
	ErrNotFound = errors.New("coupon not found")
	ErrExpired  = errors.New("coupon expired")
)

// 使う側が、必要なメソッドだけをinterfaceにする
type Store interface {
	Find(ctx context.Context, code string) (Coupon, error)
}

type Service struct {
	store Store
	now   func() time.Time // 現在時刻を得る関数。テストで差し替える
}

func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// Redeem は、期限内のクーポンなら使用を認める。
func (s *Service) Redeem(ctx context.Context, code string) error {
	c, err := s.store.Find(ctx, code)
	if err != nil {
		return err
	}
	if !s.now().Before(c.ExpiresAt) {
		return ErrExpired
	}
	return nil
}
