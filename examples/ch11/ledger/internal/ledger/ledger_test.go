package ledger_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"

	"example.com/ledger/internal/ledger"
	"example.com/ledger/internal/memstore"
	"example.com/ledger/internal/sqlstore"
)

// eachStore は、Storeの2つの実装それぞれに、同じテストを実行する。
func eachStore(t *testing.T, fn func(t *testing.T, svc *ledger.Service)) {
	t.Helper()
	db, err := sql.Open("fakedb", t.Name()) // テストごとに別のDB
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sqlStore, err := sqlstore.New(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}

	stores := map[string]ledger.Store{"mem": memstore.New(), "sql": sqlStore}
	for name, store := range stores {
		t.Run(name, func(t *testing.T) {
			fn(t, ledger.NewService(store))
		})
	}
}

// setup は、口座を作って入金しておく。
func setup(t *testing.T, svc *ledger.Service, balances map[string]int64) {
	t.Helper()
	ctx := context.Background()
	for id, amount := range balances {
		if _, err := svc.CreateAccount(ctx, id); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
		if amount == 0 {
			continue
		}
		if _, err := svc.Deposit(ctx, "seed-"+id, id, amount); err != nil {
			t.Fatalf("deposit %s: %v", id, err)
		}
	}
}

func wantBalance(t *testing.T, svc *ledger.Service, id string, want int64) {
	t.Helper()
	a, err := svc.Account(context.Background(), id)
	if err != nil {
		t.Fatalf("account %s: %v", id, err)
	}
	if a.Balance != want {
		t.Errorf("%s の残高 = %d, want %d", id, a.Balance, want)
	}
}

func TestTransfer(t *testing.T) {
	eachStore(t, func(t *testing.T, svc *ledger.Service) {
		setup(t, svc, map[string]int64{"alice": 1000, "bob": 0})

		if _, err := svc.Transfer(context.Background(), "t1", "alice", "bob", 300); err != nil {
			t.Fatal(err)
		}
		wantBalance(t, svc, "alice", 700)
		wantBalance(t, svc, "bob", 300)
	})
}

// 失敗した送金は、何も変えない
func TestFailureChangesNothing(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		amount   int64
		want     error
	}{
		{"残高が足りない", "alice", "bob", 5000, ledger.ErrInsufficient},
		{"送り元がない", "nobody", "bob", 100, ledger.ErrAccountNotFound},
		{"送り先がない", "alice", "nobody", 100, ledger.ErrAccountNotFound},
		{"金額が0", "alice", "bob", 0, ledger.ErrInvalid},
		{"自分あて", "alice", "alice", 100, ledger.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eachStore(t, func(t *testing.T, svc *ledger.Service) {
				setup(t, svc, map[string]int64{"alice": 1000, "bob": 0})

				_, err := svc.Transfer(context.Background(), "t1", tt.from, tt.to, tt.amount)
				if !errors.Is(err, tt.want) {
					t.Fatalf("err = %v, want %v", err, tt.want)
				}
				wantBalance(t, svc, "alice", 1000)
				wantBalance(t, svc, "bob", 0)
			})
		})
	}
}

// 同じキーの送金は、何度依頼しても1回だけ実行される
func TestIdempotent(t *testing.T) {
	eachStore(t, func(t *testing.T, svc *ledger.Service) {
		ctx := context.Background()
		setup(t, svc, map[string]int64{"alice": 1000, "bob": 0})

		first, err := svc.Transfer(ctx, "t1", "alice", "bob", 300)
		if err != nil {
			t.Fatal(err)
		}
		again, err := svc.Transfer(ctx, "t1", "alice", "bob", 300)
		if err != nil {
			t.Fatal(err)
		}
		if !again.CreatedAt.Equal(first.CreatedAt) {
			t.Errorf("2回目の結果が1回目と違う: %v, %v", again, first)
		}
		wantBalance(t, svc, "alice", 700)
		wantBalance(t, svc, "bob", 300)

		// 同じキーで、内容の違う依頼
		_, err = svc.Transfer(ctx, "t1", "alice", "bob", 999)
		if !errors.Is(err, ledger.ErrKeyReused) {
			t.Errorf("err = %v, want ErrKeyReused", err)
		}
	})
}

// 多数の送金を同時に実行しても、お金は増えも減りもしない
func TestConcurrent(t *testing.T) {
	eachStore(t, func(t *testing.T, svc *ledger.Service) {
		ctx := context.Background()
		ids := []string{"a", "b", "c", "d"}
		setup(t, svc, map[string]int64{"a": 1000, "b": 1000, "c": 1000, "d": 1000})

		var wg sync.WaitGroup
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				rng := rand.New(rand.NewPCG(uint64(g), 0))
				for i := 0; i < 100; i++ {
					from, to := ids[rng.IntN(4)], ids[rng.IntN(4)]
					key := fmt.Sprintf("g%d-%d", g, i)
					amount := rng.Int64N(800) + 1
					for n := 0; n < 2; n++ { // 同じ依頼を2回ずつ送る
						_, err := svc.Transfer(ctx, key, from, to, amount)
						if err != nil && !errors.Is(err, ledger.ErrInsufficient) && !errors.Is(err, ledger.ErrInvalid) {
							t.Errorf("transfer: %v", err)
						}
					}
				}
			}()
		}
		wg.Wait()

		var total int64
		for _, id := range ids {
			a, err := svc.Account(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if a.Balance < 0 {
				t.Errorf("%s の残高が負: %d", id, a.Balance)
			}
			entries, err := svc.Entries(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			var sum int64
			for _, e := range entries {
				sum += e.Amount
			}
			if sum != a.Balance {
				t.Errorf("%s: 記録の合計 %d と残高 %d が合わない", id, sum, a.Balance)
			}
			total += a.Balance
		}
		if total != 4000 {
			t.Errorf("残高の合計 = %d, want 4000", total)
		}
	})
}
