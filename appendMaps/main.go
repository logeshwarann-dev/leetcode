package main

import (
	"fmt"
	"maps"
)

func main() {

	map1 := map[string]string{}

	map2 := map[string]string{
		"pod3": "123",
		"pod4": "456",
	}

	maps.Copy(map1, map2)

	fmt.Println("Appended MAp: ", map1)

}
