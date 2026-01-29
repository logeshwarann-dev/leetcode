package main

import "fmt"

func main() {
	fmt.Println(1 % 2)

	// str := "string123s"
	// for index, val := range str {
	// 	fmt.Println(string(val), " ", string(str[index:]))
	// }
	// strs := []string{"act", "pots", "tops", "cat", "stop", "hat"}
	// fmt.Println(GroupAnagrams(strs))
}

// func GroupAnagrams(input []string) [][]string {

// 	anagramMap := make(map[string][]string)
// 	result := [][]string{}
// 	for _, eachStr := range input {
// 		key := sortString(eachStr)
// 		if _, ok := anagramMap[key]; ok {
// 			anagramMap[key] = append(anagramMap[key], eachStr)
// 			continue
// 		}
// 		anagramMap[key] = []string{eachStr}
// 	}

// 	for _, eachArr := range anagramMap {
// 		result = append(result, eachArr)
// 	}
// 	return result
// }

// func sortString(input string) string {
// 	runeSlice := []rune(input)
// 	slices.Sort(runeSlice)
// 	res := ""
// 	for _, eachRune := range runeSlice {
// 		res = fmt.Sprintf("%v%v", res, eachRune)
// 	}
// 	return res
// }

/*
var EvenNumCount, OddNumCount int

func main() {

	var wg sync.WaitGroup
	var mutex sync.Mutex
	numChan := make(chan int, 100)

	workers := 2

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go checkNum(numChan, &wg, &mutex)
	}

	for val := range 250 {
		numChan <- val
	}
	close(numChan)
	wg.Wait()

	fmt.Println("Even Num count: ", EvenNumCount, "| Odd count: ", OddNumCount)

}

func checkNum(numsChan <-chan int, wg *sync.WaitGroup, mu *sync.Mutex) {
	defer wg.Done()
	for num := range numsChan {
		if num%2 == 0 {
			mu.Lock()
			EvenNumCount += 1
			mu.Unlock()
		} else {
			mu.Lock()
			OddNumCount += 1
			mu.Unlock()
		}
	}

}

*/
