package main

import (
	"errors"
	"fmt"
	"log"
)

/*

Linked List is a popular data structure where each data is linked to another by memory address and it forms a series of data
which is efficient for insertion/deletion.

Node is an entity in Linkedlist which contains data and the pointer to next node.

Head is the first node in LinkedList
Tail is the last node in LinkedList

Operations:
Traversal
Insert
Delete
Search
Size
*/

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	size int
	head *Node
}

func main() {
	newLinkList := LinkedList{}
	newLinkList.InsertAtStart(30)
	newLinkList.InsertAtEnd(40)
	newLinkList.InsertAtEnd(44)
	newLinkList.InsertAtEnd(53)
	if err := newLinkList.InsertAt(35, 2); err != nil {
		log.Println(err)
	}
	newLinkList.InsertAtStart(80)
	newLinkList.InsertAtStart(120)
	fmt.Println("Size of LinkedList:", newLinkList.size)
	newLinkList.Print()
	fmt.Println("Is Element Present: ", newLinkList.Search(33))
	if err := newLinkList.DeleteFromEnd(); err != nil {
		log.Println(err)
	}
	newLinkList.Print()
	if err := newLinkList.Delete(3); err != nil {
		log.Println(err)
	}
	newLinkList.Print()
	// newLinkList.DeleteFromStart()
	newLinkList.Print()
	fmt.Println("Size of LinkedList:", newLinkList.size)
	newLinkList.head = reverseBetween(newLinkList.head, 2, 4)
	newLinkList.Print()

}

func reverse(head *Node) *Node {
	if head == nil {
		return nil
	}
	var prev, next *Node
	curr := head
	for curr.next != nil {
		prev = curr.next
		curr.next = next

		next = curr
		curr = prev
	}
	if curr.next == nil {
		curr.next = next
	}

	return curr

}

func (linkList *LinkedList) InsertAtStart(value int) {
	newNode := Node{data: value, next: nil}
	if linkList.head == nil {
		linkList.head = &newNode
		linkList.size += 1
		return
	}
	tempNode := linkList.head
	newNode.next = tempNode
	linkList.head = &newNode
	linkList.size += 1
}

func (linkList *LinkedList) InsertAtEnd(value int) {
	newNode := Node{data: value, next: nil}
	currentNode := linkList.head
	for currentNode.next != nil {
		currentNode = currentNode.next
	}
	currentNode.next = &newNode
	linkList.size += 1
}

func (linkList *LinkedList) InsertAt(value int, position int) error {
	if position > linkList.size {
		return errors.New("invalid position - must be <= size")
	} else if position < 2 {
		return errors.New("invalid position - must be > 1")
	}
	newNode := Node{data: value, next: nil}
	currentNode := linkList.head
	for i := 2; i < position; i++ {
		currentNode = currentNode.next
	}
	tempNode := currentNode.next
	currentNode.next = &newNode
	newNode.next = tempNode
	linkList.size += 1
	return nil
}

func (linkList *LinkedList) DeleteFromStart() {
	targetNode := linkList.head
	nextNode := linkList.head.next
	targetNode.next = nil
	linkList.head = nextNode
	linkList.size -= 1
}

func (linkList *LinkedList) DeleteFromEnd() error {
	if linkList.size < 2 {
		return errors.New("no tail node present")
	}
	currentNode := linkList.head
	for i := 1; i < linkList.size-1; i++ {
		currentNode = currentNode.next
	}
	currentNode.next = nil
	linkList.size -= 1
	return nil
}

func (linkList *LinkedList) Delete(position int) error {
	if position > linkList.size {
		return errors.New("invalid position - must be <= size")
	} else if position < 2 {
		return errors.New("invalid position - must be > 1")
	}

	currentNode := linkList.head
	for i := 2; i < position; i++ {
		currentNode = currentNode.next
	}
	targetNode := currentNode.next
	currentNode.next = nil
	otherNode := targetNode.next
	targetNode.next = nil
	currentNode.next = otherNode
	linkList.size -= 1
	return nil
}

func (linkList *LinkedList) Search(target int) bool {
	currentNode := linkList.head
	for currentNode != nil {
		if currentNode.data == target {
			return true
		}
		currentNode = currentNode.next
	}
	return false
}

func (linkList *LinkedList) Print() {
	currentNode := linkList.head
	for currentNode != nil {
		fmt.Printf("%v -> ", currentNode.data)
		currentNode = currentNode.next
	}
	fmt.Println()
}
