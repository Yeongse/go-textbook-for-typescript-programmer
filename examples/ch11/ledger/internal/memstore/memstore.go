// Package memstore は、データをメモリに持つ ledger.Store の実装。
package memstore

import (
	"context"
	"sync"

	"example.com/ledger/internal/ledger"
)

type Store struct {
	mu        sync.Mutex // 以下のすべてを守る
	balances  map[string]int64
	transfers map[string]ledger.Transfer
	entries   []ledger.Entry
}

func New() *Store {
	return &Store{
		balances:  map[string]int64{ledger.External: 0},
		transfers: map[string]ledger.Transfer{},
	}
}

func (s *Store) CreateAccount(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.balances[id]; ok {
		return ledger.ErrAccountExists
	}
	s.balances[id] = 0
	return nil
}

func (s *Store) GetAccount(_ context.Context, id string) (ledger.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	balance, ok := s.balances[id]
	if !ok {
		return ledger.Account{}, ledger.ErrAccountNotFound
	}
	return ledger.Account{ID: id, Balance: balance}, nil
}

func (s *Store) GetTransfer(_ context.Context, id string) (ledger.Transfer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.transfers[id]
	if !ok {
		return ledger.Transfer{}, ledger.ErrTransferNotFound
	}
	return t, nil
}

func (s *Store) ListEntries(_ context.Context, account string) ([]ledger.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []ledger.Entry
	for _, e := range s.entries {
		if e.Account == account {
			out = append(out, e)
		}
	}
	return out, nil
}

// InTx は、鍵を取ったまま fn を実行する。トランザクションは1つずつ順に走る。
func (s *Store) InTx(_ context.Context, fn func(ledger.Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	t := &tx{s: s}
	if err := fn(t); err != nil {
		for i := len(t.undo) - 1; i >= 0; i-- { // 行った変更を、逆の順に取り消す
			t.undo[i]()
		}
		return err
	}
	return nil
}

type tx struct {
	s    *Store
	undo []func()
}

func (t *tx) InsertTransfer(_ context.Context, tr ledger.Transfer) error {
	if _, ok := t.s.transfers[tr.ID]; ok {
		return ledger.ErrDuplicate
	}
	t.s.transfers[tr.ID] = tr
	t.undo = append(t.undo, func() { delete(t.s.transfers, tr.ID) })
	return nil
}

func (t *tx) Debit(_ context.Context, account string, amount int64) error {
	balance, ok := t.s.balances[account]
	if !ok {
		return ledger.ErrAccountNotFound
	}
	if balance < amount {
		return ledger.ErrInsufficient
	}
	return t.add(account, -amount)
}

func (t *tx) Credit(_ context.Context, account string, amount int64) error {
	return t.add(account, amount)
}

func (t *tx) add(account string, delta int64) error {
	if _, ok := t.s.balances[account]; !ok {
		return ledger.ErrAccountNotFound
	}
	t.s.balances[account] += delta
	t.undo = append(t.undo, func() { t.s.balances[account] -= delta })
	return nil
}

func (t *tx) InsertEntry(_ context.Context, e ledger.Entry) error {
	t.s.entries = append(t.s.entries, e)
	t.undo = append(t.undo, func() { t.s.entries = t.s.entries[:len(t.s.entries)-1] })
	return nil
}
