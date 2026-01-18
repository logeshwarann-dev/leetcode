package bubblesort

func Sort(nums []int) []int {

	// left pointer remains the same - 0
	// right pointer keeps moving from last index towards 0 for each iteration
	// In each iteration, adjacent elements are compared and larger element would move to i+1 position

	lastIndex := len(nums) - 1
	return bubbleSort(nums, lastIndex)
}

func bubbleSort(nums []int, lastIndex int) []int {
	if lastIndex <= 0 { // base case
		return nums
	}
	nums = swap(nums, lastIndex)
	return bubbleSort(nums, lastIndex-1)
}

func swap(nums []int, lastIndex int) []int {
	for i := 0; i < lastIndex; i++ {
		if nums[i] > nums[i+1] {
			temp := nums[i]
			nums[i] = nums[i+1]
			nums[i+1] = temp
		}
	}
	return nums
}
