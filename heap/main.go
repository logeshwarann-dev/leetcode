package main

import "fmt"

type minHeap struct {
	array []int
}

func (h *minHeap) push(num int) {
	h.array = append(h.array, num)
	h.array = heapifyUp(h.array)
}

func (h *minHeap) pop() int {
	deleted := h.array[0]
	h.array = h.array[1:]
	h.array = heapifyDown(h.array)
	return deleted
}

func getParent(childIndex int) int {
	return (childIndex - 1) / 2
}

func getLeftChild(parentIndex int) int {
	return (2 * parentIndex) + 1
}

func getRightChild(parentIndex int) int {
	return (2 * parentIndex) + 2
}

func heapifyUp(heapArr []int) []int {
	currentIndex := len(heapArr) - 1
	for heapArr[getParent(currentIndex)] > heapArr[currentIndex] {
		heapArr = swap(heapArr, getParent(currentIndex), currentIndex)
		currentIndex = getParent(currentIndex)
	}
	return heapArr
}

func swap(arr []int, src int, target int) []int {
	arr[src], arr[target] = arr[target], arr[src]
	return arr
}

func heapifyDown(heapArr []int) []int {
	lastIndex := len(heapArr) - 1
	currentIndex := 0
	leftChild, rightChild := getLeftChild(currentIndex), getRightChild(currentIndex)
	childNodeToCompare := 0
	// compare the children nodes and find the smallest
	for leftChild <= lastIndex {
		if leftChild == lastIndex {
			childNodeToCompare = leftChild
		} else if heapArr[leftChild] < heapArr[rightChild] {
			childNodeToCompare = leftChild
		} else {
			childNodeToCompare = rightChild
		}

		// compare the smallest children with parent and swap
		if heapArr[currentIndex] > heapArr[childNodeToCompare] {
			heapArr = swap(heapArr, currentIndex, childNodeToCompare)
			currentIndex = childNodeToCompare
			leftChild, rightChild = getLeftChild(currentIndex), getRightChild(currentIndex)
		} else {
			return heapArr
		}
	}
	return heapArr
}

func newHeap() *minHeap {
	return new(minHeap)
}

func main() {
	h1 := newHeap()
	h1.push(35)
	h1.push(11)
	h1.push(23)
	h1.push(25)
	h1.push(17)
	h1.push(19)
	h1.push(30)
	h1.push(15)
	h1.push(8)
	h1.push(22)
	fmt.Println("Heap after Push: ", h1.array)
	h1.pop()
	fmt.Println("Heap after Pop: ", h1.array)
	h1.push(2)
	h1.push(128)
	fmt.Println("Heap after Push: ", h1.array)
	h1.pop()
	fmt.Println("Heap after Pop: ", h1.array)
}
