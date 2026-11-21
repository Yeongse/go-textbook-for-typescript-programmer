package main

import (
	"errors"
	"fmt"
)

func saveBad() error {
	err := errors.New("disk full")
	fmt.Println("ログ: save に失敗:", err) // 記録して、さらに返す
	return err
}

func handleBad() error {
	if err := saveBad(); err != nil {
		fmt.Println("ログ: handle に失敗:", err) // 上の層でもまた記録する
		return err
	}
	return nil
}

func saveGood() error {
	return errors.New("disk full")
}

func handleGood() error {
	if err := saveGood(); err != nil {
		return fmt.Errorf("handle order 42: %w", err) // 文脈を足して返すだけ
	}
	return nil
}

func main() {
	if err := handleBad(); err != nil {
		fmt.Println("ログ: リクエスト失敗:", err)
	}
	fmt.Println("---")
	if err := handleGood(); err != nil {
		fmt.Println("ログ: リクエスト失敗:", err) // いちばん上で1回だけ記録する
	}
}
