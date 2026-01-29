package main

import "fmt"

/*

printSolidSquare(5):
*****
*****
*****
*****
*****


*/

func printSolidSquare(size int) { // time complexity : O(n^2)
	character := "*"
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			fmt.Print(character)
		}
		fmt.Println()
	}
}
