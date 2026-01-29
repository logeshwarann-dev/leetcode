package main

import (
	"fmt"
	"strings"
)

func main() {

	solution := Solution{}
	input := []string{"act", "pots", "tops", "cat", "stop", "hat", "", ""}
	fmt.Println("Input: ", input)
	encoded := solution.Encode(input)
	output := solution.Decode(encoded)
	fmt.Println("Output: ", output)
}

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	delimiter := "|=|"
	encoded := ""
	if len(strs) == 0 {
		return "emptyInput"
	}
	for index, val := range strs {
		if encoded == "" && index == 0 {
			encoded = val
			continue
		}
		encoded = fmt.Sprintf("%s%s%s", encoded, delimiter, val)
	}
	fmt.Println("Encoded: ", encoded)
	return encoded
}

func (s *Solution) Decode(encoded string) []string {
	if encoded == "emptyInput" {
		return []string{}
	}
	delimiter := "|=|"
	decoded := strings.Split(encoded, delimiter)
	fmt.Println("Decoded: ", decoded)
	return decoded
}
