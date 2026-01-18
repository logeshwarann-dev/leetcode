package main

import (
	"container/list"
	"fmt"
)

func main() {

	// input := "({[]})"

	// strSlice := []string{}

	// for _, eachChar := range input {
	// 	eachEle := string(eachChar)
	// 	strSlice = append(strSlice, eachEle)
	// }

	// // output := isValid(input)

	// fmt.Println(strSlice)

	inputArr := []int{1, 2, 2, 3, 5, 6, 8}
	deleteNthNode(inputArr)

}

func deleteNthNode(inputArr []int) {
	linkedList := list.New()

	for _, element := range inputArr {
		linkedList.PushBack(element)
	}
	fmt.Println("Last Val in LL: ", linkedList.Back().Value)

	fmt.Println("Value: ", linkedList.Back().Prev().Value)

}

/*
func isValid(s string) bool {

	if len(s)%2 != 0 {
		return false
	}

	stack := list.New()

	parenthesisMap := map[rune]rune{')': '(', ']': '[', '}': '{'}

	for _, eachChar := range s {
		if _, ok := parenthesisMap[eachChar]; !ok {
			stack.PushBack(eachChar)
			continue
		}
		if stack.Len() > 0 {
			lastElement := stack.Back()
			lastChar := lastElement.Value.(rune)
			if lastChar == parenthesisMap[eachChar] {
				stack.Remove(lastElement)
			} else {
				return false
			}
		} else {
			return false
		}
	}

	return stack.Len() == 0

}

*/
