package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/ledger/internal/httpapi"
	"example.com/ledger/internal/ledger"
	"example.com/ledger/internal/memstore"
	"example.com/ledger/internal/sqlstore"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", ":18081", "待ち受けるアドレス")
	storeKind := flag.String("store", "mem", "保存先（mem または sql）")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	// 終了の合図を受けたら、ctx が取り消される
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 部品を、下の層から順に組み立てる
	store, closeStore, err := openStore(ctx, *storeKind)
	if err != nil {
		return err
	}
	defer closeStore()

	svc := ledger.NewService(store)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.New(svc, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	logger.Info("listening", "addr", *addr, "store", *storeKind)

	select {
	case err := <-serveErr: // 起動に失敗した
		return err
	case <-ctx.Done(): // 終了の合図
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func openStore(ctx context.Context, kind string) (ledger.Store, func(), error) {
	switch kind {
	case "mem":
		return memstore.New(), func() {}, nil
	case "sql":
		db, err := sql.Open("fakedb", "ledger")
		if err != nil {
			return nil, nil, fmt.Errorf("open db: %w", err)
		}
		db.SetMaxOpenConns(10)
		if err := db.PingContext(ctx); err != nil {
			db.Close()
			return nil, nil, fmt.Errorf("ping db: %w", err)
		}
		store, err := sqlstore.New(ctx, db)
		if err != nil {
			db.Close()
			return nil, nil, err
		}
		return store, func() { db.Close() }, nil
	default:
		return nil, nil, fmt.Errorf("unknown store %q", kind)
	}
}
