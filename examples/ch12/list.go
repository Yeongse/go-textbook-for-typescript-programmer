package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverse(head *ListNode) *ListNode {
	var prev *ListNode
	for cur := head; cur != nil; {
		next := cur.Next // 先を覚えておく
		cur.Next = prev  // 向きを逆にする
		prev, cur = cur, next
	}
	return prev
}

func fromSlice(vals []int) *ListNode {
	dummy := &ListNode{} // 先頭の前に置く、仮のノード
	tail := dummy
	for _, v := range vals {
		tail.Next = &ListNode{Val: v}
		tail = tail.Next
	}
	return dummy.Next
}

func toSlice(head *ListNode) []int {
	var out []int
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func main() {
	fmt.Println(toSlice(reverse(fromSlice([]int{1, 2, 3, 4}))))
	fmt.Println(toSlice(reverse(nil)))
}
