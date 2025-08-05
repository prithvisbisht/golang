package main

import "fmt"

func main() {

	// If else Statements in Go
	fmt.Println("If else Statements in Go")

	// Basic if statement
	if 7%2 == 0 {
		fmt.Println("7 is even")
	} else {
		fmt.Println("7 is odd")
	}

	// If statement with initialization
	if num := 9; num < 0 {
		fmt.Println(num, "is negative")
	} else if num < 10 {
		fmt.Println(num, "is single digit")
	} else {
		fmt.Println(num, "is double digit or more")
	}

	// If statement with multiple conditions
	if a, b := 1, 2; a < b {
		fmt.Println("a is less than b")
	} else if a > b {
		fmt.Println("a is greater than b")
	} else {
		fmt.Println("a is equal to b")
	}
	// There is no ternary operator in Go, but you can achieve similar functionality with if-else statements.
	
	// For Loops in Go
	fmt.Println("For Loops in Go")

	// Iteration using a traditional for loop or using for loop as while loop
    i := 1
    for i <= 3 {
        fmt.Println(i)
        i = i + 1
    }

	// Iteration using a normal for loop with a condition
    for j := 0; j < 3; j++ {
        fmt.Println(j)
    }
	
	// Iteration using a for loop with a range
    for i := range 5 {
        fmt.Println("range", i)
    }

	// Unconditional for loop
    for {
        fmt.Println("loop")
        break
    }

    // For loops for String
    for i, j:= range "Hello World!" {
           fmt.Printf("The index number of %c is %d\n", j, i)
        }

    // For loops for Maps
    mmap := map[int]string{
            22:"22",
            33:"33",
            44:"44",
        }

    for key, value:= range mmap {
       fmt.Println(key, value)
    }

    // For loops for Channels
    varChannel := make(chan int)
    go func(){
        varChannel <- 100
        varChannel <- 1000
       varChannel <- 10000
       varChannel <- 100000
       close(varChannel)
    }()
    for i:= range varChannel {
       fmt.Println(i)
    }

	// Switch Statements in Go
	fmt.Println("Switch Statements in Go")
	switch day := 3; day {
	case 1:
		fmt.Print("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	default:
		fmt.Println("Invalid day")
	}

	// Advanced Switch Statements in Go
	fmt.Println("Advanced Switch Statements in Go")
	whatAmI := func(i interface{}) {
        switch t := i.(type) {
        case bool:
            fmt.Println("I'm a bool")
        case int:
            fmt.Println("I'm an int")
        default:
            fmt.Printf("Don't know type %T\n", t)
        }
    }
    whatAmI(true)
    whatAmI(1)
    whatAmI("hey")
}