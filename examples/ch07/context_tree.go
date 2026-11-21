package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	root, cancelRoot := context.WithCancel(context.Background())
	defer cancelRoot()
	child, cancelChild := context.WithCancel(root)
	grand, cancelGrand := context.WithTimeout(child, time.Hour)
	defer cancelGrand()
	sibling, cancelSibling := context.WithCancel(root)
	defer cancelSibling()

	cancelChild() // 途中のcontextを取り消す

	fmt.Println("root:   ", root.Err())
	fmt.Println("child:  ", child.Err())
	fmt.Println("grand:  ", grand.Err())
	fmt.Println("sibling:", sibling.Err())
}
