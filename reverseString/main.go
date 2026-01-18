package main

import (
	"fmt"
	"strings"
)

func main() {

	// data := []int{1, 2, 3}
	num := -1001
	// str := "Racecar"
	// str = strings.ToLower(str)
	if num < 0 {
		num *= -1
	}
	str := fmt.Sprintf("%v", num)
	fmt.Println(str)
	data := []rune(str)
	reverse(data)
	revStr := string(data)
	if strings.Compare(str, revStr) == 0 {
		fmt.Println("Palindrome: ", revStr)
	} else {
		fmt.Println("Not a Palindrome")
	}

}

func reverse(input []rune) {
	for x, y := 0, len(input)-1; x < y; x, y = x+1, y-1 {
		input[x], input[y] = input[y], input[x]
	}
}
