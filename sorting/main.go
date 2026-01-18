package main

import (
	"fmt"

	"example.xom/bubblesort"
)

func main() {
	inputArr := []int{4, -1, 8, 20892, 0, 484, 25, 81, 1, 4}
	// inputArr := []rune("9842151817")
	// fmt.Println("Sorted Array: ", mergeSort.SortArray(inputArr))
	fmt.Println("Sorted Array: ", bubblesort.Sort(inputArr))
}
