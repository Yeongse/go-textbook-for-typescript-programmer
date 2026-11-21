// Package ledger は、口座のあいだの送金を、複式で記録する。
package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// External は、このサービスの外を表す口座。入金の出どころになる。
const External = "external"

var (
	ErrInvalid          = errors.New("invalid request")
	ErrAccountNotFound  = errors.New("account not found")
	ErrAccountExists    = errors.New("account already exists")
	ErrTransferNotFound = errors.New("transfer not found")
	ErrInsufficient     = errors.New("insufficient funds")
	ErrDuplicate        = errors.New("duplicate transfer")
	ErrKeyReused        = errors.New("idempotency key reused for a different request")
)

type Account struct {
	ID      string `json:"id"`
	Balance int64  `json:"balance"`
}

// Transfer は、1回の送金。IDは冪等キーを兼ねる。
type Transfer struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Amount    int64     `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

// Entry は、1つの口座の増減。1回の送金は、合計が0になる2つのEntryを作る。
type Entry struct {
	TransferID string `json:"transfer_id"`
	Account    string `json:"account"`
	Amount     int64  `json:"amount"`
}

// Store は、Serviceが保存先に求める操作。
type Store interface {
	CreateAccount(ctx context.Context, id string) error
	GetAccount(ctx context.Context, id string) (Account, error)
	GetTransfer(ctx context.Context, id string) (Transfer, error)
	ListEntries(ctx context.Context, account string) ([]Entry, error)

	// InTx は、fn の中の操作を、すべて行うか、1つも行わないかのどちらかにする。
	InTx(ctx context.Context, fn func(tx Tx) error) error
}

// Tx は、トランザクションの中でだけ使える操作。
type Tx interface {
	InsertTransfer(ctx context.Context, t Transfer) error           // 同じIDがあれば ErrDuplicate
	Debit(ctx context.Context, account string, amount int64) error  // 残高が足りなければ ErrInsufficient
	Credit(ctx context.Context, account string, amount int64) error // 残高を増やす
	InsertEntry(ctx context.Context, e Entry) error
}

type Service struct {
	store Store
	now   func() time.Time
}

func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

func (s *Service) CreateAccount(ctx context.Context, id string) (Account, error) {
	if id == "" || id == External {
		return Account{}, fmt.Errorf("%w: account id", ErrInvalid)
	}
	if err := s.store.CreateAccount(ctx, id); err != nil {
		return Account{}, fmt.Errorf("create account %s: %w", id, err)
	}
	return Account{ID: id}, nil
}

// Deposit は、外から口座へ入金する。
func (s *Service) Deposit(ctx context.Context, key, account string, amount int64) (Transfer, error) {
	return s.apply(ctx, Transfer{ID: key, From: External, To: account, Amount: amount})
}

// Transfer は、口座から口座へ送金する。
func (s *Service) Transfer(ctx context.Context, key, from, to string, amount int64) (Transfer, error) {
	if from == External || to == External {
		return Transfer{}, fmt.Errorf("%w: external account", ErrInvalid)
	}
	return s.apply(ctx, Transfer{ID: key, From: from, To: to, Amount: amount})
}

func (s *Service) apply(ctx context.Context, t Transfer) (Transfer, error) {
	switch {
	case t.ID == "":
		return Transfer{}, fmt.Errorf("%w: idempotency key is required", ErrInvalid)
	case t.Amount <= 0:
		return Transfer{}, fmt.Errorf("%w: amount must be positive", ErrInvalid)
	case t.From == t.To:
		return Transfer{}, fmt.Errorf("%w: from and to must differ", ErrInvalid)
	}
	t.CreatedAt = s.now().UTC()

	err := s.store.InTx(ctx, func(tx Tx) error {
		// ① 送金を記録する。同じキーが処理済みなら、ここで ErrDuplicate
		if err := tx.InsertTransfer(ctx, t); err != nil {
			return err
		}
		// ② 送り元を減らす
		if t.From == External {
			if err := tx.Credit(ctx, External, -t.Amount); err != nil {
				return err
			}
		} else if err := tx.Debit(ctx, t.From, t.Amount); err != nil {
			return err
		}
		// ③ 送り先を増やす
		if err := tx.Credit(ctx, t.To, t.Amount); err != nil {
			return err
		}
		// ④ 増減を、合計が0になる2行で記録する
		if err := tx.InsertEntry(ctx, Entry{t.ID, t.From, -t.Amount}); err != nil {
			return err
		}
		return tx.InsertEntry(ctx, Entry{t.ID, t.To, t.Amount})
	})
	if errors.Is(err, ErrDuplicate) {
		return s.replay(ctx, t)
	}
	if err != nil {
		return Transfer{}, fmt.Errorf("transfer %s: %w", t.ID, err)
	}
	return t, nil
}

// replay は、同じキーの依頼が処理済みのとき、保存してある結果を返す。
func (s *Service) replay(ctx context.Context, t Transfer) (Transfer, error) {
	prev, err := s.store.GetTransfer(ctx, t.ID)
	if err != nil {
		return Transfer{}, fmt.Errorf("transfer %s: %w", t.ID, err)
	}
	if prev.From != t.From || prev.To != t.To || prev.Amount != t.Amount {
		return Transfer{}, fmt.Errorf("transfer %s: %w", t.ID, ErrKeyReused)
	}
	return prev, nil
}

func (s *Service) Account(ctx context.Context, id string) (Account, error) {
	return s.store.GetAccount(ctx, id)
}

func (s *Service) Entries(ctx context.Context, account string) ([]Entry, error) {
	if _, err := s.store.GetAccount(ctx, account); err != nil {
		return nil, err
	}
	return s.store.ListEntries(ctx, account)
}
