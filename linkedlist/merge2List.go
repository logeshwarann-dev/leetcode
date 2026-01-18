package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {

	if list1 == nil {
		return list2
	} else if list2 == nil {
		return list1
	}
	currentNodeInList1 := list1
	currentNodeInList2 := list2
	var mergedListNode *ListNode
	for (currentNodeInList1 != nil) && (currentNodeInList2 != nil) {
		if currentNodeInList1.Val <= currentNodeInList2.Val {
			newNode := ListNode{Val: currentNodeInList1.Val, Next: nil}
			if mergedListNode == nil {
				mergedListNode = &newNode
				continue
			}
			mergedListNode.Next = &newNode
			currentNodeInList1 = currentNodeInList1.Next
		} else if currentNodeInList2.Val <= currentNodeInList1.Val {
			newNode := ListNode{Val: currentNodeInList2.Val, Next: nil}
			if mergedListNode == nil {
				mergedListNode = &newNode
				continue
			}
			mergedListNode.Next = &newNode
			currentNodeInList2 = currentNodeInList2.Next
		}
	}

	return mergedListNode
}
