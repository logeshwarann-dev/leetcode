package main

import (
	"errors"
	"fmt"
	"log"
)

type Node struct {
	data      int
	leftNode  *Node
	rightNode *Node
}

type BinaryTree struct {
	root *Node
}

func NewBinaryTree() *BinaryTree {
	log.Println("creating new tree")
	return &BinaryTree{
		root: nil,
	}
}

func (bt *BinaryTree) Insert(value int) {
	log.Println("inserting value: ", value)
	if bt.root == nil {
		bt.root = &Node{data: value, leftNode: nil, rightNode: nil}
		log.Println("Added root node")
		return
	}
	currentNode := bt.root
	for currentNode != nil {
		if value <= currentNode.data {
			//left
			if currentNode.leftNode != nil {
				currentNode = currentNode.leftNode
			} else {
				currentNode.leftNode = &Node{data: value, leftNode: nil, rightNode: nil}
				return
			}
		} else {
			//right
			if currentNode.rightNode != nil {
				currentNode = currentNode.rightNode
			} else {
				currentNode.rightNode = &Node{data: value, leftNode: nil, rightNode: nil}
				return
			}
		}
	}
}

func (bt *BinaryTree) Remove(value int) error {

	return errors.New("value not found")
}

func (bt *BinaryTree) PrintTree() {
	currentNode := bt.root
	fmt.Println(currentNode.data)
	for currentNode != nil {
		if currentNode.leftNode != nil {
			fmt.Println(currentNode.leftNode.data)
		}
		if currentNode.rightNode != nil {
			fmt.Println(currentNode.rightNode.data)
		}
		currentNode = currentNode.leftNode
	}
}

// func PrintSubTree(parentNode *Node) {
// 	if parentNode != nil {
// 		return
// 	} else {
// 		fmt.Println(parentNode.data)
// 	}
// }

func main() {
	binaryTree := NewBinaryTree()
	binaryTree.Insert(20)
	binaryTree.Insert(10)
	binaryTree.Insert(12)
	binaryTree.Insert(79)
	binaryTree.Insert(37)
	binaryTree.PrintTree()
	log.Println("Inverting Binary Tree...")
	invertTree(binaryTree.root)
	binaryTree.PrintTree()
}

func invertTree(root *Node) *Node {

	if root == nil {
		return nil
	}

	tmpNode := root.leftNode
	root.leftNode = root.rightNode
	root.rightNode = tmpNode
	invertTree(root.leftNode)
	invertTree(root.rightNode)
	return root
}
