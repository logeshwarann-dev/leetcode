package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
)

func main() {
	nums := []int{-1, 0, 1, 2, -1, -4}
	fmt.Println("Output: ", removeDuplicate(nums))
}

func threeSum(nums []int) [][]int {
	var diff, totalSum int
	output := [][]int{}
	duplicateFinder := make(map[string][]int)
	for index, num := range nums {
		diff = totalSum - num
		set := []int{num}
		twoSumArr := twoSum(nums, index, diff)
		if len(twoSumArr) > 0 {
			for _, k := range twoSumArr {
				set = append(set, nums[k])
			}
			key := getKey(set)
			if _, ok := duplicateFinder[key]; !ok {
				output = append(output, set)
			}
			duplicateFinder[key] = set
		}
	}
	return output
}

func twoSum(nums []int, skipIndex int, target int) []int {
	var diff int
	tracker := make(map[int]int)
	for i := range nums {
		if i == skipIndex {
			continue
		}
		diff = target - nums[i]
		if j, ok := tracker[diff]; ok {
			if skipIndex != j && j != i && skipIndex != i {
				return []int{j, i}
			}
		}
		tracker[nums[i]] = i
	}
	return []int{}
}

func getKey(arr []int) string {
	delimiter := ","
	key := ""
	slices.Sort(arr)
	for _, val := range arr {
		key = fmt.Sprintf("%s%s%s", key, delimiter, strconv.Itoa(val))
	}
	return key
}

func removeDuplicate(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}
	sort.Ints(nums)

	i := 0

	for j := 1; j < len(nums); j++ {
		if nums[j] != nums[i] {
			i++
			nums[i] = nums[j]
		}
	}
	return nums[:i+1]
}
