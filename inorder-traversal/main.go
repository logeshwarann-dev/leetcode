package main

import "fmt"

/*
 Definition for a binary tree node. */
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func main() {
	root := TreeNode{Val: 60}
	node1 := TreeNode{Val: 30}
	node2 := TreeNode{Val: 50}
	root.Left = &node1
	root.Right = &node2
	inorderTraversal(&root)
}

var Output = []int{}

func inorderTraversal(root *TreeNode) []int {
	inOrder(root)
	fmt.Println("Res: ", Output)
	return Output
}

func inOrder(node *TreeNode) {
	if node != nil {
		inOrder(node.Left)
		fmt.Println("appending node val")
		Output = append(Output, node.Val)
		inOrder(node.Right)
	}
}
