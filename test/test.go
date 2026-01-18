package main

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
