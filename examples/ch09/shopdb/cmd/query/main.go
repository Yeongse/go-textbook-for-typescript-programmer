package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "example.com/shopdb/fakedb" // ドライバを登録する。名前は使わないので _ でimportする
)

type Account struct {
	ID      string
	Balance int64
}

// 1行を取得する
func findAccount(ctx context.Context, db *sql.DB, id string) (Account, error) {
	var a Account
	err := db.QueryRowContext(ctx,
		"SELECT id, balance FROM accounts WHERE id = ?", id,
	).Scan(&a.ID, &a.Balance) // 列の順に、変数のポインタを渡す
	if err != nil {
		return Account{}, fmt.Errorf("find account %s: %w", id, err)
	}
	return a, nil
}

// 複数行を取得する
func listAccounts(ctx context.Context, db *sql.DB) ([]Account, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, balance FROM accounts ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close() // 使い終わった接続をプールに返す

	var out []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.Balance); err != nil {
			return nil, fmt.Errorf("list accounts: %w", err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil { // 途中でエラーになって終わっていないか
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	return out, nil
}

func main() {
	ctx := context.Background()

	db, err := sql.Open("fakedb", "query") // 接続のプールを用意する
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	for _, a := range []Account{{"bob", 500}, {"alice", 1000}} {
		_, err := db.ExecContext(ctx,
			"INSERT INTO accounts (id, balance) VALUES (?, ?)", a.ID, a.Balance)
		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println(findAccount(ctx, db, "alice"))

	_, err = findAccount(ctx, db, "carol")
	fmt.Println(err)
	fmt.Println(errors.Is(err, sql.ErrNoRows))

	fmt.Println(listAccounts(ctx, db))
}
