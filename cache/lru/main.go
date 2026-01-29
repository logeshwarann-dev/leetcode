package main

import "fmt"

type LinkedList struct {
	head *Node
	tail *Node
}
type Node struct {
	key  int
	val  int
	prev *Node
	next *Node
	// | left dummy | <=> | right dummy |
	// insert a node at the right end
	// delete a node at the left end
}

type LRUCache struct {
	// map
	tracker map[int]*Node
	// doubly linkedlist
	list LinkedList
	cap  int
}

func Constructor(capacity int) LRUCache {
	hashMap := make(map[int]*Node, capacity)
	leftNode := &Node{}
	rightNode := &Node{}
	leftNode.next, rightNode.prev = rightNode, leftNode

	lruCache := LRUCache{
		tracker: hashMap,
		list: LinkedList{
			head: leftNode,
			tail: rightNode,
		},
		cap: capacity,
	}
	return lruCache
}

func (this *LRUCache) Get(key int) int {
	if _, ok := this.tracker[key]; !ok {
		return -1
	}
	node := this.tracker[key]
	this.list.insertAtRight(node)
	res := node.val
	return res
}

func (this *LRUCache) Put(key int, value int) {
	if node, ok := this.tracker[key]; ok { // update the value of key
		node.val = value
		this.list.insertAtRight(node)
		return
	}
	if this.cap == len(this.tracker) { // key eviction
		key := this.list.removeAtLeft()
		delete(this.tracker, key)
	}
	newNode := &Node{key: key, val: value}
	this.list.insertAtRight(newNode)
	this.tracker[key] = newNode
}

func (list *LinkedList) insertAtRight(node *Node) {
	if node.prev != nil && node.next != nil {
		node.prev.next = node.next
		node.next.prev = node.prev
	}
	node.next = list.tail
	list.tail.prev.next = node
	node.prev = list.tail.prev
	list.tail.prev = node
}

func (list *LinkedList) removeAtLeft() int {
	if list.head.next.next != nil {
		target := list.head.next
		target.next.prev = list.head
		list.head.next = target.next
		target.prev, target.next = nil, nil
		return target.key
	}
	return -1
}

func (list *LinkedList) print() {
	cur := list.head
	for cur != nil {
		fmt.Print("|", cur.val, "|", "-")
		cur = cur.next
	}
	fmt.Println()
}
