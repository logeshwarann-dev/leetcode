package main

import "fmt"

// func main() {

// 	numSlice := []int{}

// 	for range 5 {
// 		numSlice = append(numSlice, 1)
// 	}

// 	fmt.Println("1)Num Slice: ", numSlice)
// 	// newSlice := []int{}

// 	// for index, element := range numSlice {
// 	// 	if index == len(numSlice)-1 {
// 	// 		break
// 	// 	}
// 	// 	newSlice = append(newSlice, element)
// 	// }

// 	// numSlice = newSlice

// 	lastIndex := len(numSlice) - 1
// 	numSlice = numSlice[:lastIndex]

// 	fmt.Println("2)Num Slice: ", numSlice)

// }

// type Stack struct {
// 	slice []string
// }

// func (s *Stack) Pop() string {
// 	deletedElement := s.slice[len(s.slice)-1]
// 	s.slice = s.slice[:len(s.slice)-1]
// 	return deletedElement
// }

// func (s *Stack) Push(num string) {
// 	s.slice = append(s.slice, num)
// }

// func simplifyPath(path string) string {
// 	stack := Stack{}
// 	currentStr := ""
// 	for _, letter := range path + "/" {
// 		eachStr := string(letter)
// 		if eachStr == "/" {
// 			if currentStr == ".." && len(stack.slice) > 0 {
// 				stack.Pop()
// 			} else if currentStr != "" && currentStr != "." {
// 				stack.Push(currentStr)
// 			}
// 			currentStr = ""
// 		} else {
// 			currentStr += eachStr
// 		}
// 	}
// 	res := ""
// 	for _, s := range stack.slice {
// 		res = fmt.Sprintf("%s/%s", res, s)
// 	}
// 	return res
// }

// func main() {
// 	input := "/root/../dir1/dir2/.."
// 	fmt.Println("Output: ", simplifyPath(input))
// }

func main() {
	testStack := NewStack()
	for i := range 10 {
		i *= 2
		testStack.Push(i)
	}
	Print(testStack.head)
	testStack.Pop()
	testStack.Pop()
	Print(testStack.head)
	fmt.Println("First Val: ", testStack.Peek())
	fmt.Println("Is empty: ", testStack.IsEmpty())

}

func Print(head *ListNode) {
	currentNode := head
	for currentNode != nil {
		fmt.Printf("%v -> ", currentNode.Val)
		currentNode = currentNode.Next
	}
	fmt.Println()
}
