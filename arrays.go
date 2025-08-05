package main

import "fmt"


func printArray(arr [5]int) {
    for i := 0; i < len(arr); i++ {
        fmt.Println("Element", i, ":", arr[i])
    }
}

func main() {

    // Arrays in Go
	fmt.Println("Arrays in Go")

	// Basic array declaration and initialization
	var a [5]int // default values are 0
    fmt.Println("emp:", a)

	// accessing and setting values in an array
    a[4] = 100
    fmt.Println("set:", a)
    fmt.Println("get:", a[4])

    // Length of an array
    fmt.Println("len:", len(a))

    // Array initialisatoin with values
    var c [5]int = [5]int{1, 2, 3, 4, 5}
    fmt.Println("dcl:", c)

    // Array initialisatoin with shorthand syntax
    b := [5]int{1, 2, 3, 4, 5}
    fmt.Println("dcl:", b)

    // Array initialisatoin without specifying the size
    b = [...]int{1, 2, 3, 4, 5}
    fmt.Println("dcl:", b)

    // array initialisatoin with specific indices 
    b = [...]int{100, 3: 400, 500} // specifying index 3 as 400, others default to 0
    fmt.Println("idx:", b)

    // Multidimensional arrays in Go
    fmt.Println("Multidimensional Arrays in Go")
    var twoD [2][3]int
    for i := 0; i < 2; i++ {
        for j := 0; j < 3; j++ {
            twoD[i][j] = i + j
        }
    }
    fmt.Println("2d: ", twoD)

    // Shorthand syntax for multidimensional arrays
    fmt.Println("Shorthand Multidimensional Arrays in Go")
    twoD = [2][3]int{
        {1, 2, 3},
        {1, 2, 3},
    }
    fmt.Println("2d: ", twoD)

    // Copying arrays in Go
    fmt.Println("Copying Arrays in Go")
    var source = [5]int{10, 20, 30, 40, 50}
    var destination [5]int = source // This creates a copy of the array
    fmt.Println("Source:", source)
    fmt.Println("Destination:", destination)

    // Passing arrays to functions in Go
    fmt.Println("Passing Arrays to Functions in Go")
    printArray(source) // Passing the array to a function

    
}
