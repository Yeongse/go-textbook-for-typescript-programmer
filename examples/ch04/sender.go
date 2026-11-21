package main

import "fmt"

// 使う側が、必要なメソッドだけを interface として決める
type Sender interface {
	Send(to, body string) error
}

func Welcome(s Sender, to string) error {
	return s.Send(to, "ようこそ")
}

// 本番用：実際に送る（ここでは表示するだけ）
type consoleSender struct{}

func (consoleSender) Send(to, body string) error {
	fmt.Println("送信:", to, body)
	return nil
}

// テスト用：送った宛先を記録するだけ
type fakeSender struct {
	sent []string
}

func (f *fakeSender) Send(to, body string) error {
	f.sent = append(f.sent, to)
	return nil
}

func main() {
	if err := Welcome(consoleSender{}, "a@example.com"); err != nil {
		fmt.Println(err)
	}

	fake := &fakeSender{}
	if err := Welcome(fake, "b@example.com"); err != nil {
		fmt.Println(err)
	}
	fmt.Println(fake.sent)
}
