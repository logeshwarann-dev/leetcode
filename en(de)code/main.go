package main

import "fmt"

func main() {

	inputArr := []string{"This", "is", "LeetCode", "1345", "&(*@^#S)"}
	singleStr := encode(inputArr)
	fmt.Println("Encoded: ", singleStr)
	fmt.Println("Decoded: ", decode(singleStr))
}

func encode(input []string) string {
	separationKey := "|"
	encodedStr := ""
	for _, eachStr := range input {
		encodedStr = fmt.Sprintf("%v%v%v", encodedStr, eachStr, separationKey)
	}
	return encodedStr
}

func decode(encodedStr string) []string {
	decodedArr := []string{}
	separationKey := "|"
	eachStr := ""
	for _, eachChar := range encodedStr {
		if string(eachChar) == separationKey {
			decodedArr = append(decodedArr, eachStr)
			eachStr = ""
		} else {
			eachStr = fmt.Sprintf("%v%v", eachStr, string(eachChar))
		}
	}
	return decodedArr
}
