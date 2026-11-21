package main

import "fmt"

type UserID int    // 型定義：int をもとにした新しい型
type Seconds = int // エイリアス：int の別名。型は増えない

func main() {
	var id UserID = 42 // 型のない定数はそのまま入る
	n := int(id)       // 定義した型ともとの型のあいだは、変換を書く

	var s Seconds = n // エイリアスは同じ型なので、変換は要らない

	fmt.Printf("%T %T %T\n", id, n, s)
}
