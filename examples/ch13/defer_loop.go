package main

import "fmt"

func process(names []string) {
	for _, name := range names {
		fmt.Println("開く:", name)
		defer fmt.Println("閉じる:", name) // 実行されるのは、ループの後。関数を抜けるとき
	}
	fmt.Println("ループが終わった")
}

func processEach(names []string) {
	for _, name := range names {
		func() { // 1件ぶんを関数にすると、その関数を抜けるたびに実行される
			fmt.Println("開く:", name)
			defer fmt.Println("閉じる:", name)
		}()
	}
	fmt.Println("ループが終わった")
}

func main() {
	process([]string{"a", "b"})
	fmt.Println("---")
	processEach([]string{"a", "b"})
}
