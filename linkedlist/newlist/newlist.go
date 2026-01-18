package newlist

import (
	"errors"
	"fmt"
)

// Node represents a single node in the linked list
type Node struct {
	data int
	next *Node
}

// LinkedList represents a singly linked list
type LinkedList struct {
	head *Node
	size int
}

// NewLinkedList creates and returns a new empty linked list
func NewLinkedList() *LinkedList {
	return &LinkedList{
		head: nil,
		size: 0,
	}
}

// IsEmpty returns true if the list is empty
func (ll *LinkedList) IsEmpty() bool {
	return ll.head == nil
}

// Size returns the number of elements in the list
func (ll *LinkedList) Size() int {
	return ll.size
}

// InsertAtStart adds a new node with the given value at the beginning of the list
func (ll *LinkedList) InsertAtStart(value int) {
	newNode := &Node{data: value, next: ll.head}
	ll.head = newNode
	ll.size++
}

// InsertAtEnd adds a new node with the given value at the end of the list
func (ll *LinkedList) InsertAtEnd(value int) {
	newNode := &Node{data: value, next: nil}

	if ll.head == nil {
		ll.head = newNode
		ll.size++
		return
	}

	current := ll.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
	ll.size++
}

// InsertAt adds a new node with the given value at the specified position (0-based indexing)
func (ll *LinkedList) InsertAt(value, position int) error {
	if position < 0 || position > ll.size {
		return errors.New("invalid position: must be between 0 and size")
	}

	if position == 0 {
		ll.InsertAtStart(value)
		return nil
	}

	if position == ll.size {
		ll.InsertAtEnd(value)
		return nil
	}

	newNode := &Node{data: value, next: nil}
	current := ll.head

	// Move to the node before the insertion position
	for i := 0; i < position-1; i++ {
		current = current.next
	}

	newNode.next = current.next
	current.next = newNode
	ll.size++
	return nil
}

// DeleteFromStart removes the first node from the list
func (ll *LinkedList) DeleteFromStart() error {
	if ll.head == nil {
		return errors.New("cannot delete from empty list")
	}

	ll.head = ll.head.next
	ll.size--
	return nil
}

// DeleteFromEnd removes the last node from the list
func (ll *LinkedList) DeleteFromEnd() error {
	if ll.head == nil {
		return errors.New("cannot delete from empty list")
	}

	// If only one node
	if ll.head.next == nil {
		ll.head = nil
		ll.size--
		return nil
	}

	// Find the second-to-last node
	current := ll.head
	for current.next.next != nil {
		current = current.next
	}
	current.next = nil
	ll.size--
	return nil
}

// DeleteAt removes the node at the specified position (0-based indexing)
func (ll *LinkedList) DeleteAt(position int) error {
	if position < 0 || position >= ll.size {
		return errors.New("invalid position: must be between 0 and size-1")
	}

	if position == 0 {
		return ll.DeleteFromStart()
	}

	current := ll.head
	// Move to the node before the deletion position
	for i := 0; i < position-1; i++ {
		current = current.next
	}

	current.next = current.next.next
	ll.size--
	return nil
}

// DeleteValue removes the first occurrence of the specified value
func (ll *LinkedList) DeleteValue(value int) error {
	if ll.head == nil {
		return errors.New("cannot delete from empty list")
	}

	// If the head node contains the value
	if ll.head.data == value {
		return ll.DeleteFromStart()
	}

	current := ll.head
	for current.next != nil {
		if current.next.data == value {
			current.next = current.next.next
			ll.size--
			return nil
		}
		current = current.next
	}

	return errors.New("value not found in list")
}

// Search returns true if the target value exists in the list
func (ll *LinkedList) Search(target int) bool {
	current := ll.head
	for current != nil {
		if current.data == target {
			return true
		}
		current = current.next
	}
	return false
}

// GetAt returns the value at the specified position (0-based indexing)
func (ll *LinkedList) GetAt(position int) (int, error) {
	if position < 0 || position >= ll.size {
		return 0, errors.New("invalid position: must be between 0 and size-1")
	}

	current := ll.head
	for i := 0; i < position; i++ {
		current = current.next
	}
	return current.data, nil
}

// Clear removes all elements from the list
func (ll *LinkedList) Clear() {
	ll.head = nil
	ll.size = 0
}

// Print displays the linked list in a readable format
func (ll *LinkedList) Print() {
	currentNode := ll.head
	for currentNode != nil {
		fmt.Printf("%v -> ", currentNode.data)
		currentNode = currentNode.next
	}
	fmt.Println()
}

func main() {
	// Create a new linked list
	ll := NewLinkedList()

	// Test insertions
	fmt.Println("\n1. Testing Insertions:")
	ll.InsertAtStart(10)
	ll.InsertAtEnd(20)
	ll.InsertAtEnd(30)
	ll.InsertAtEnd(35)
	ll.InsertAtStart(5)
	ll.InsertAtStart(25)
	fmt.Printf("After insertions: ")
	ll.Print()
	fmt.Printf("Size: %d\n", ll.Size())

	// Test InsertAt
	fmt.Println("\n2. Testing InsertAt:")
	if err := ll.InsertAt(15, 2); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("After inserting 15 at position 2: ")
		ll.Print()
	}

	// Test Search and Contains
	fmt.Println("\n3. Testing Search:")
	fmt.Printf("Search for 20: %t\n", ll.Search(20))

	// Test GetAt
	fmt.Println("\n4. Testing GetAt:")
	if value, err := ll.GetAt(1); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Value at position 1: %d\n", value)
	}

	// Test deletions
	fmt.Println("\n5. Testing Deletions:")
	if err := ll.DeleteFromStart(); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("After deleting from start: ")
		ll.Print()
	}

	if err := ll.DeleteFromEnd(); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("After deleting from end: ")
		ll.Print()
	}

	if err := ll.DeleteAt(1); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("After deleting at position 1: ")
		ll.Print()
	}

	if err := ll.DeleteValue(20); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("After deleting value 20: ")
		ll.Print()
	}

	// Test Clear
	fmt.Println("\n6. Testing Clear:")
	fmt.Printf("Before clear: (Size: %d)\n", ll.Size())
	ll.Clear()
	fmt.Printf("After clear: (Size: %d, IsEmpty: %t)\n", ll.Size(), ll.IsEmpty())
}
