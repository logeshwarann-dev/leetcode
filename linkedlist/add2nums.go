package main

import (
	"fmt"
	"strconv"
)

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	currentNode1 := l1
	currentNode2 := l2
	tempArr := []int{}
	list1Val := ""
	list2Val := ""
	for currentNode1 != nil {
		tempArr = append(tempArr, currentNode1.Val)
		currentNode1 = currentNode1.Next
	}
	for index := len(tempArr) - 1; index >= 0; index-- {
		list1Val = fmt.Sprintf("%v%v", list1Val, tempArr[index])
	}
	list1Total, _ := strconv.Atoi(list1Val)
	tempArr = nil
	for currentNode2 != nil {
		tempArr = append(tempArr, currentNode2.Val)
		currentNode2 = currentNode2.Next
	}
	for index := len(tempArr) - 1; index >= 0; index-- {
		list2Val = fmt.Sprintf("%v%v", list2Val, tempArr[index])
	}
	list2Total, _ := strconv.Atoi(list2Val)
	TotalSumStr := fmt.Sprintf("%v", list1Total+list2Total)
	runeArr := []rune(TotalSumStr)
	tempArr = nil
	for index := len(runeArr) - 1; index >= 0; index-- {
		eachInt, _ := strconv.Atoi(string(runeArr[index]))
		tempArr = append(tempArr, eachInt)
	}
	fmt.Println("OutputArr: ", tempArr)

	return nil
}
