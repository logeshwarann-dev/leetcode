package main

import "fmt"

/*

printRightTriangle(5):
*
**
***
****
*****


*/
func printRightTriangle(height int) { // time complexity: O((n^2 +n) / 2) => O(n^2)
	charater := "*"
	for i := 0; i < height; i++ {
		for j := 0; j <= i; j++ {
			fmt.Print(charater)
		}
		fmt.Println()
	}
}

/*

printNumberRightTriangle(5):

1
12
123
1234
12345


*/

func printNumberRightTriangle(height int) {
	for i := 1; i <= height; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print(j)
		}
		fmt.Println()
	}
}

/*

printSameNumberRightTriangle(5):
1
22
333
4444
55555

*/

func printSameNumberRightTriangle(height int) {
	val := 0
	for i := 1; i <= height; i++ {
		val = i
		for j := 1; j <= i; j++ {
			fmt.Print(val)
		}
		fmt.Println()
	}
}

/*

printInvertedRightTriangle(5):
*****
****
***
**
*

*/

func printInvertedRightTriangle(height int) {
	character := "*"
	for i := height; i > 0; i-- {
		for j := 0; j < i; j++ {
			fmt.Print(character)
		}
		fmt.Println()
	}
}

/*

printInvertedNumberRightTriangle(5)
12345
1234
123
12
1
*/
func printInvertedNumberRightTriangle(height int) {
	for i := height; i > 0; i-- {
		for j := 1; j <= i; j++ {
			fmt.Print(j)
		}
		fmt.Println()
	}
}

/*

printIsoscelesTriangle(6):

     *
    ***
   *****
  *******
 *********
***********

*/

func printIsoscelesTriangle(size int) {
	charater := "*"
	left := 0
	for i := range size {
		left = size - i
		for j := 1; j <= size+i; j++ {
			if j >= left {
				fmt.Print(charater)
				continue
			}
			fmt.Print(" ")
		}
		fmt.Println()
	}
}

/*

printInvertedIsoscelesTriangle(5)
***********
 *********
  *******
   *****
    ***
     *

*/

func printInvertedIsoscelesTriangle(size int) {
	character := "*"
	left := size
	for i := size; i >= 0; i-- {
		left = size - i
		for j := 0; j <= size+i; j++ {
			if j >= left {
				fmt.Print(character)
				continue
			}
			fmt.Print(" ")
		}
		fmt.Println()
	}
}

func printDiamond(halfHeight int) {
	character := "*"
	left := 0
	inverted := false
	for i := 0; i >= 0; {
		left = halfHeight - i
		for j := 0; j <= halfHeight+i; j++ {
			if j >= left {
				fmt.Print(character)
				continue
			}
			fmt.Print(" ")
		}

		if inverted {
			i -= 1
		} else if i < halfHeight {
			i += 1
		} else if i == halfHeight {
			inverted = true
		}
		fmt.Println()
	}
}
