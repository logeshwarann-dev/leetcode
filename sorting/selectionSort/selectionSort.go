package selectionSort

func SortArray(nums []int) []int {
	leftIndex := 0
	return selectionSort(nums, leftIndex)
}

func selectionSort(nums []int, leftIndex int) []int {
	if leftIndex >= len(nums)-1 {
		return nums
	}
	swapIndex, minVal := findMin(nums, leftIndex)
	if leftIndex != swapIndex {
		temp := nums[leftIndex]
		nums[leftIndex] = minVal
		nums[swapIndex] = temp
	}
	leftIndex += 1
	return selectionSort(nums, leftIndex)
}

func findMin(nums []int, leftIndex int) (int, int) {
	index, min := 0, nums[leftIndex]
	for i := leftIndex; i < len(nums); i++ {
		if nums[i] <= min {
			min = nums[i]
			index = i
		}
	}
	return index, min
}
