package main

import "fmt"

func main() {
    fmt.Println("Printing Something from go format")

    // Go Print operations
    fmt.Println("This is a simple Go program that prints a message to the console.")
    fmt.Println("String " + " Concatenation ")
	fmt.Println("1+1 =", 1+1)
	fmt.Println("7.0/3.0 =", 7.0/3.0)
	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)

    // Go Variables 
    var initial = "initial"
    fmt.Println(initial)

    // Go supports multiple variable declarations
    var b, c int = 1, 2
    fmt.Println(b, c)

    // Go supports type inference
    var d = true
    fmt.Println(d)

    // Go supports short variable declarations
    var e int //default value is 0
    var f bool //default value is false
    var g string //default value is empty string
    var h float64  //default value is 0
    fmt.Println(e,f,g,h)

    // Short variable declaration with type inference
    i := "apple"
    fmt.Println(i)

    // Constants in Go
    const Pi = 3.14
    fmt.Println("Single constant value defination in Go: ", Pi)

    // Constants can also be declared in a block
    const (
        constA = 1
        constB = "constant string"
        constC = false
    )

    fmt.Println("Multiple constants declarations in go: ", constA, constB, constC)
}   