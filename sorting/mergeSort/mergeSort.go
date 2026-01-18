package mergeSort

func SortArray(nums []int) []int {

	left, right := 0, len(nums)-1
	return mergeSort(nums, left, right)
}

func mergeSort(nums []int, left int, right int) []int {

	if left >= right {
		return nums
	}
	mid := ((right - left) / 2) + left
	nums = mergeSort(nums, left, mid)
	nums = mergeSort(nums, mid+1, right)
	return merge(nums, left, mid, right)

}

func merge(nums []int, low int, mid int, high int) []int {
	mergedArr := []int{}
	left := low
	right := mid + 1
	for left <= mid && right <= high {
		if nums[left] <= nums[right] {
			mergedArr = append(mergedArr, nums[left])
			left += 1
		} else {
			mergedArr = append(mergedArr, nums[right])
			right += 1
		}
	}

	for left <= mid {
		mergedArr = append(mergedArr, nums[left])
		left += 1
	}

	for right <= high {
		mergedArr = append(mergedArr, nums[right])
		right += 1
	}

	for index, eachVal := range mergedArr {
		nums[low+index] = eachVal
	}

	return nums
}
