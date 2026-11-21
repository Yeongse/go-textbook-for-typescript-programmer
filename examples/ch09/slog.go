package main

import (
	"errors"
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)) // 1行1件のJSONで出力する

	logger.Info("order created", "order_id", 42, "amount", 1200)
	logger.Error("payment failed", "order_id", 42, "err", errors.New("card declined"))
}
