package main

import "fmt"

type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

// 深さ優先。再帰で書く
func maxDepth(n *TreeNode) int {
	if n == nil {
		return 0
	}
	return 1 + max(maxDepth(n.Left), maxDepth(n.Right))
}

// 幅優先。キューで、1段ずつ処理する
func levelOrder(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}
	var out [][]int
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		size := len(queue) // いまの段にあるノードの数
		level := make([]int, 0, size)
		for i := 0; i < size; i++ {
			n := queue[0]
			queue = queue[1:] // 先頭を取り出す
			level = append(level, n.Val)
			if n.Left != nil {
				queue = append(queue, n.Left)
			}
			if n.Right != nil {
				queue = append(queue, n.Right)
			}
		}
		out = append(out, level)
	}
	return out
}

func main() {
	root := &TreeNode{3,
		&TreeNode{Val: 9},
		&TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}},
	}
	fmt.Println(maxDepth(root), levelOrder(root))
}
