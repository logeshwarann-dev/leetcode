package main

import "fmt"

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
	hashMap := make(map[int]*ListNode)
	cur := head
	index := 0
	for cur != nil {
		hashMap[index] = cur
		index++
		cur = cur.Next
	}
	fmt.Println("HashMap: ", hashMap)
	n := len(hashMap)
	i, k := 1, 0
	cur = head
	for j := 1; j < n; j++ {
		fmt.Println("inside for loop")
		if len(hashMap) == 0 {
			break
		}
		k = i
		if j%2 != 0 {
			k = n - i
		} else {
			i++
			fmt.Println("Skip case: cur: ", cur)
			cur = cur.Next
			delete(hashMap, k)
			continue
		}
		fmt.Println("K val: ", k)
		newNode := hashMap[k]
		fmt.Println("cur: ", cur, " | newNode: ", newNode)
		if cur.Next == newNode {
			cur.Next.Next = nil
			break
		}
		newNode.Next = cur.Next
		cur.Next = newNode
		cur = newNode
		fmt.Println("cur: ", cur)
		delete(hashMap, k)
	}
	fmt.Println("headnode: ", head)

}

func reverseBetween(head *Node, left int, right int) *Node {
	reversedListHead := head
	cur := head
	for i := 1; i < left-1 && cur.next != nil; i++ {
		cur = cur.next
	}
	nodeTobeReversed := cur.next
	if cur == head && left == 1 {
		nodeTobeReversed = cur
	}
	reversedStartNode, endStartNode := reverseNodes(nodeTobeReversed, right, left)
	if nodeTobeReversed == head {
		reversedListHead = reversedStartNode
	} else {
		cur.next = reversedStartNode
	}
	cur = reversedStartNode
	fmt.Println("reversedStartNode: ", cur)
	for cur.next != nil {
		cur = cur.next
	}
	cur.next = endStartNode
	return reversedListHead

}

func reverseNodes(node *Node, lastIndex int, startIndex int) (*Node, *Node) {

	cur := node
	var prev, next *Node
	for i := startIndex; i < lastIndex && cur.next != nil; i++ {
		fmt.Println("index: ", i, "| cur: ", cur)
		prev = cur.next
		cur.next = next

		next = cur
		cur = prev
	}
	lastNode := cur
	endStartNode := cur.next
	lastNode.next = next
	fmt.Println("lastNode: ", lastNode, "endStartNode: ", endStartNode)
	return lastNode, endStartNode

}
