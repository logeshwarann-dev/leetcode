package main

import (
	"fmt"
	"slices"
	"strings"
)

type Stack struct {
	Score []string
}

func NewStack() Stack {
	myStack := Stack{}
	return myStack
}

func (this *Stack) Push(element string) {
	this.Score = append(this.Score, element)
}

func (this *Stack) Pop() string {
	deletedElement := this.Score[len(this.Score)-1]
	this.Score = this.Score[:len(this.Score)-2]
	return deletedElement
}

func (this *Stack) Peek() string {
	return this.Score[len(this.Score)-1]
}

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	delimiter := "|=|"
	encoded := ""
	for _, val := range strs {
		if val == "" {
			val = delimiter
		}
		if encoded == "" {
			encoded = val
			continue
		}
		encoded = fmt.Sprintf("%s%s%s", encoded, delimiter, val)
	}
	fmt.Println("Encoded: ", encoded)
	return encoded
}

func (s *Solution) Decode(encoded string) []string {
	delimiter := "|=|"
	decoded := strings.Split(encoded, delimiter)
	fmt.Println("Decoded: ", decoded)
	return decoded
}

func mergeArr(nums1 []int, m int, nums2 []int, n int) {
	for i := range n {
		nums1[m+i] = nums2[i]
	}
	slices.Sort(nums1)
}
