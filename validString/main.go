package main

import (
	"fmt"
	"time"
	"unicode"
)

func main() {

	input := "Test-Partn1-Eq"
	startTime := time.Now()
	fmt.Println("Is Valid Name: ", isValidString(input))
	fmt.Println("Execution Time: ", time.Since(startTime))

}

// func isValidString(str string) bool { // input := "Test-Partn1-Eq"
// 	for l, r := 0, len(str)-1; l <= r; l, r = l+1, r-1 {
// 		if !(unicode.IsLetter(rune(str[l])) || unicode.IsNumber(rune(str[l])) || str[l] == byte('-')) || !(unicode.IsLetter(rune(str[r])) || unicode.IsNumber(rune(str[r])) || str[r] == byte('-')) {
// 			return false
// 		}
// 	}

// 	return true
// }

func isValidString(str string) bool {
	for _, ch := range str {
		if !(unicode.IsLetter(ch) || unicode.IsNumber(ch) || ch == '-') {
			return false
		}
	}
	return true
}
