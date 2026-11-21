package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "example.com/shopdb/fakedb"
)

var ErrInsufficient = errors.New("insufficient balance")

func transfer(ctx context.Context, db *sql.DB, from, to string, amount int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback() // Commitしたあとなら、何もしない

	_, err = tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, from)
	if err != nil {
		return fmt.Errorf("withdraw: %w", err)
	}

	var balance int64
	err = tx.QueryRowContext(ctx,
		"SELECT balance FROM accounts WHERE id = ?", from).Scan(&balance)
	if err != nil {
		return fmt.Errorf("check balance: %w", err)
	}
	if balance < 0 {
		return ErrInsufficient // deferのRollbackが、引き落としを取り消す
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, to)
	if err != nil {
		return fmt.Errorf("deposit: %w", err)
	}

	return tx.Commit()
}

func balances(ctx context.Context, db *sql.DB) string {
	var a, b int64
	if err := db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = ?", "alice").Scan(&a); err != nil {
		log.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = ?", "bob").Scan(&b); err != nil {
		log.Fatal(err)
	}
	return fmt.Sprintf("alice=%d bob=%d", a, b)
}

func main() {
	ctx := context.Background()
	db, err := sql.Open("fakedb", "tx")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	for id, balance := range map[string]int64{"alice": 1000, "bob": 500} {
		if _, err := db.ExecContext(ctx, "INSERT INTO accounts (id, balance) VALUES (?, ?)", id, balance); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println(transfer(ctx, db, "alice", "bob", 300), balances(ctx, db))
	fmt.Println(transfer(ctx, db, "alice", "bob", 5000), balances(ctx, db))
}
