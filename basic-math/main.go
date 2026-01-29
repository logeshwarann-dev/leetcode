package main

import (
	"fmt"
	"math"
)

func main() {
	input := 21
	// fmt.Println("Factorial of ", input, " : ", factorial(input))
	// fmt.Println("Fibonacci series of ", input, ": ", fibonacciSeries(input))
	fmt.Println("Factorial Series of ", input, ": ", factorialSeries(input))
	// fmt.Println(input, " is a Armstrong Number: ", checkIfArmstrongNumber(input))
	// fmt.Println("Reverse number of ", input, " : ", reverseNumber(input))
	// fmt.Println("Count digits of ", input, " : ", countDigits(input))
	// fmt.Println(input, "is a Palindrome : ", checkIfPalindrome(input))
	// fmt.Println(input, " is a Prime Number : ", checkPrimeNumber(input))
	// n1, n2 := 20, 15
	// fmt.Println("GCD of ", n1, " and ", n2, " : ", greatestCommonFactor(n1, n2))
}

func checkIfArmstrongNumber(input int) bool {
	digits := []int{}
	num := input
	for num > 0 {
		digits = append(digits, num%10)
		num = num / 10
	}
	digits = append(digits, num)
	exp := len(digits)
	var sum float64
	for _, val := range digits {
		sum += math.Pow(float64(val), float64(exp))
	}
	return int(sum) == input
}

func reverseNumber(num int) int {
	number := num
	var output, digit int
	for number != 0 {
		digit = number % 10
		number /= 10
		if number > math.MaxInt32/10 || number < math.MaxInt32/10 {
			return 0
		}
		output = (10 * output) + digit
	}
	return output
}

func countDigits(num int) int {
	var count int
	for num != 0 {
		count += 1
		num /= 10
	}
	return count
}

func checkIfPalindrome(num int) bool {

	number := num
	var result, digit int
	for number != 0 {
		digit = number % 10
		number /= 10
		result = (10 * result) + digit
	}
	return result == num
}

func greatestCommonFactor(n1 int, n2 int) int {
	for n2 != 0 {
		n1, n2 = n2, n1%n2 // Parallel assignment makes this very clean in Go
	}
	return n1
	// var gcd int
	// n1Factors := map[int]struct{}{1: {}}
	// n2Factors := map[int]struct{}{1: {}}
	// for i := range n1 {
	// 	i += 1
	// 	if n1%i == 0 {
	// 		n1Factors[i] = struct{}{}
	// 	}
	// }
	// for i := range n2 {
	// 	i += 1
	// 	if n2%i == 0 {
	// 		n2Factors[i] = struct{}{}
	// 	}
	// }

	// for factor := range n1Factors {
	// 	if _, ok := n2Factors[factor]; ok {
	// 		if factor > gcd {
	// 			gcd = factor
	// 		}
	// 	}
	// }
	// return gcd
}

func checkPrimeNumber(num int) bool {
	for i := 2; i < num; i++ {
		if num%i == 0 {
			return false
		}
	}
	return true
}

func factorialSeries(size int) []int {
	if size <= 0 {
		return []int{}
	}
	output := make([]int, size)
	output[0] = 1
	for i := 1; i < size; i++ {
		output[i] = (i + 1) * output[i-1]
	}
	return output
}

func reverseArray(nums []int) {
	for left, right := 0, len(nums)-1; left < right; left, right = left+1, right-1 {
		nums[left], nums[right] = nums[right], nums[left]
	}
}

func fibonacciSeries(size int) []int {
	switch size {
	case 0:
		return []int{}
	case 1:
		return []int{0}
	}
	output := make([]int, size)
	output[0], output[1] = 0, 1
	for i := 2; i < size; i++ {
		output[i] = output[i-1] + output[i-2]
	}
	return output
}
