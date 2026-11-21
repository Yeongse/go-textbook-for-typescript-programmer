package main

import "fmt"

type Status int

const (
	Active    Status = iota // 0
	Suspended               // 1
	Closed                  // 2
)

func (s Status) String() string {
	switch s {
	case Active:
		return "active"
	case Suspended:
		return "suspended"
	case Closed:
		return "closed"
	}
	return fmt.Sprintf("Status(%d)", int(s))
}

func main() {
	s := Suspended
	fmt.Println(s, int(s))

	var zero Status
	fmt.Println(zero) // ゼロ値は、最初の定数と同じになる

	fmt.Println(Status(99)) // 定義していない数も、この型の値になれる
}
