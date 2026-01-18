package main

import "slices"

func groupAnagrams(strs []string) [][]string {

	anagramMap := make(map[string][]string)

	for _, element := range strs {
		keyArr := []rune(element)
		slices.Sort(keyArr)
		key := string(keyArr)
		anagramMap[key] = append(anagramMap[key], element)
	}

	output := [][]string{}
	for _, value := range anagramMap {
		output = append(output, value)
	}
	return output
}
