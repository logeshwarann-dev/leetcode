package main

import "fmt"

func search(nums []int, target int) int {
	pivot := findSmallestElement(nums)

	output := findTarget(nums[:pivot], target)
	fmt.Println("Left side: ", output)
	if output == -1 {
		output = findTarget(nums[pivot:], target) + pivot

	}
	return output
}

func findSmallestElement(nums []int) int {
	lowVal := nums[0]
	index := 0
	for i, num := range nums {
		if num < lowVal {
			lowVal = num
			index = i
		}
	}
	return index
}

func findTarget(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l < r {
		mid := ((r - l) / 2) + 1
		if nums[mid] == target {
			return mid
		} else if nums[mid] < target {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}
	return -1
}

func main() {
	input := []int{3, 4, 5, 6, 1, 2}
	fmt.Println("Search: ", search(input, 2))
}
