package main

import "fmt"

func main()  {
	// Creating a map with string->int mapping
	m := make(map[string]int)
	m["foo"] = 1
	m["bar"] = 2
	m["baz"] = 3


	// Printing the map
	fmt.Println("Printing map: ", m)

	//Iterating over the map
	for key, value := range m {
		fmt.Println("Key:", key, "Value:", value)
	}

	// deleting a key from the map
	delete(m, "bar")
	fmt.Println("After deleting 'bar':", m)

	// Checking if a key exists in the map	
	if value, exists := m["baz"]; exists {
		fmt.Println("Key 'baz' exists with value:", value)
	} else {
		fmt.Println("Key 'baz' does not exist")
	}

	//maps package contains functions for working with maps


}