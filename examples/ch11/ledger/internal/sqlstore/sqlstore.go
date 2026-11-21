// Package sqlstore は、database/sql を使う ledger.Store の実装。
package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"example.com/ledger/internal/fakedb"
	"example.com/ledger/internal/ledger"
)

type Store struct {
	db *sql.DB
}

func New(ctx context.Context, db *sql.DB) (*Store, error) {
	s := &Store{db: db}
	err := s.CreateAccount(ctx, ledger.External)
	if err != nil && !errors.Is(err, ledger.ErrAccountExists) {
		return nil, fmt.Errorf("create external account: %w", err)
	}
	return s, nil
}

// isDuplicate は、一意制約の違反かどうかを判定する。判定のしかたは、ドライバごとに違う。
func isDuplicate(err error) bool {
	return errors.Is(err, fakedb.ErrDuplicate)
}

func (s *Store) CreateAccount(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO accounts (id, balance) VALUES (?, ?)`, id, 0)
	if isDuplicate(err) {
		return ledger.ErrAccountExists
	}
	return err
}

func (s *Store) GetAccount(ctx context.Context, id string) (ledger.Account, error) {
	var a ledger.Account
	err := s.db.QueryRowContext(ctx,
		`SELECT id, balance FROM accounts WHERE id = ?`, id,
	).Scan(&a.ID, &a.Balance)
	if errors.Is(err, sql.ErrNoRows) {
		return ledger.Account{}, ledger.ErrAccountNotFound
	}
	return a, err
}

func (s *Store) GetTransfer(ctx context.Context, id string) (ledger.Transfer, error) {
	var t ledger.Transfer
	err := s.db.QueryRowContext(ctx,
		`SELECT id, from_account, to_account, amount, created_at FROM transfers WHERE id = ?`, id,
	).Scan(&t.ID, &t.From, &t.To, &t.Amount, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ledger.Transfer{}, ledger.ErrTransferNotFound
	}
	return t, err
}

func (s *Store) ListEntries(ctx context.Context, account string) ([]ledger.Entry, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT transfer_id, account, amount FROM entries WHERE account = ?`, account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ledger.Entry
	for rows.Next() {
		var e ledger.Entry
		if err := rows.Scan(&e.TransferID, &e.Account, &e.Amount); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) InTx(ctx context.Context, fn func(ledger.Tx) error) error {
	sqlTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer sqlTx.Rollback() // Commitしたあとなら、何もしない

	if err := fn(&tx{sqlTx}); err != nil {
		return err
	}
	return sqlTx.Commit()
}

type tx struct {
	tx *sql.Tx
}

func (t *tx) InsertTransfer(ctx context.Context, tr ledger.Transfer) error {
	_, err := t.tx.ExecContext(ctx,
		`INSERT INTO transfers (id, from_account, to_account, amount, created_at) VALUES (?, ?, ?, ?, ?)`,
		tr.ID, tr.From, tr.To, tr.Amount, tr.CreatedAt)
	if isDuplicate(err) { // idの一意制約が、同じキーの2回目をはじく
		return ledger.ErrDuplicate
	}
	return err
}

func (t *tx) Debit(ctx context.Context, account string, amount int64) error {
	// 残高が足りるときだけ引く。確認と更新を、1つの文で行う
	res, err := t.tx.ExecContext(ctx,
		`UPDATE accounts SET balance = balance - ? WHERE id = ? AND balance >= ?`,
		amount, account, amount)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		return nil
	}

	// 1行も更新されなかった。口座がないのか、残高が足りないのかを見分ける
	var id string
	err = t.tx.QueryRowContext(ctx, `SELECT id FROM accounts WHERE id = ?`, account).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ledger.ErrAccountNotFound
	}
	if err != nil {
		return err
	}
	return ledger.ErrInsufficient
}

func (t *tx) Credit(ctx context.Context, account string, amount int64) error {
	res, err := t.tx.ExecContext(ctx,
		`UPDATE accounts SET balance = balance + ? WHERE id = ?`, amount, account)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ledger.ErrAccountNotFound
	}
	return nil
}

func (t *tx) InsertEntry(ctx context.Context, e ledger.Entry) error {
	_, err := t.tx.ExecContext(ctx,
		`INSERT INTO entries (id, transfer_id, account, amount) VALUES (?, ?, ?, ?)`,
		e.TransferID+"/"+e.Account, e.TransferID, e.Account, e.Amount)
	return err
}
