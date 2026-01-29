package main

// Stack - LIFO
// push, pop, peek, isEmpty, size

type ListNode struct {
	Val  int
	Next *ListNode
}

type Stack struct {
	head *ListNode
}

func NewStack() *Stack {
	return &Stack{
		head: nil,
	}
}

func (s *Stack) Push(num int) {
	newNode := &ListNode{Val: num, Next: s.head}
	s.head = newNode
}

func (s *Stack) Pop() int {
	if s.IsEmpty() {
		return -1
	}
	val := s.head.Val
	s.head = s.head.Next
	return val
}

func (s *Stack) Size() int {
	cur := s.head
	var length int
	for cur.Next != nil {
		cur = cur.Next
		length++
	}
	return length
}

func (s *Stack) Peek() int {
	return s.head.Val
}

func (s *Stack) IsEmpty() bool {
	return s.head == nil
}
