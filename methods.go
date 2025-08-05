package main

import (
	"fmt"
)

// Call by value Method declaration in Go
func multiply(a, b int) int {
	return a * b
}

// Call by reference Method declaration in Go
func multiplyReference(a, b *int) int {
	*a++
	*b++
	return *a * *b
}

// Function with multiple return values
func getValues() (int, int) {
	return 1, 2
}

// Variadic function declaration in Go
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Function with a regular parameter and a variadic parameter
func greet(prefix string, nums ...int) {
	fmt.Println(prefix)
	for _, n := range nums {
		fmt.Println("Number:", n)
	}
}

// Passing anonymous function as an argument
func anonFunc(printStrings func(p, q string) string) {
	fmt.Println(printStrings("Hello", "World"))
}

// Returning anonymous function
func anonymousFunction() func(i, j string) string {
	myFunc := func(i, j string) string {
		return i + j + "from an anonymous function!"
	}
	return myFunc
}

// Closure function example
func adder() func(int) int {
	sum := 0
	return func(x int) int {
		sum += x
		return sum
	}
}

// defination of a recursive function
func fact(n int) int {
    if n == 0 {
        return 1
    }
    return n * fact(n-1)
}

func main() {

	fmt.Println("Methods in Go")

	//Call by value
	result := multiply(5, 10)
	fmt.Printf("\nThe result of multiplying 5 and 10 is: %d\n", result)

	// Call by reference
	a := 5
	b := 10
	result = multiplyReference(&a, &b)
	fmt.Printf("\nThe result of multiplying 5 and 10 is: %d. Value of a: %d, b: %d\n", result, a, b)

	//Variadic function. Methods with variable number of arguments
	fmt.Printf("\nThe sum of 1, 2, 3, 4, 5 is: %d\n", sum(1, 2, 3, 4, 5))
	fmt.Printf("The sum of 4, 5 is: %d\n", sum(4, 5))
	fmt.Println("Sum of no numbers:", sum())

	// Function with a regular parameter and a variadic parameter
	greet("\nHello, here are the numbers:", 1, 2, 3, 4, 5)
	greet("Greetings, only one number:", 42)

	// Function with multiple return values
	val1, val2 := getValues()
	fmt.Printf("\nReturned values: %d, %d\n", val1, val2)

	// Anonymous function
	func() {
		fmt.Println("\nHola Amigos from an anonymous function!")
	}()

	// Assigning an anonymous function to a variable
	anonymousFunc := func() {
		fmt.Println("\nHola Amigos from an anonymous function in a variable!")
	}
	anonymousFunc()

	// Passing arguments to an anonymous function
	func(ele string) {
		fmt.Println(ele)
	}("Yolo")

	// Passing an anonymous function as an argument
	value := func(p, q string) string {
		return p + q + "!!!"
	}
	anonFunc(value)

	// Returning an anonymous function
	responseAnon := anonymousFunction()
	fmt.Println(responseAnon("Hola ", "Amigos "))

	// Blank identifier usage
	_, err := fmt.Println("This is a blank identifier example")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("No error occurred.")
	}

	// Functions closures : A closure is a function that captures the surrounding state. It access variables from its surrounding scope even after that scope has finished executing.
	pos, neg := adder(), adder()
	fmt.Println("\nClosure example:")
	fmt.Println("Positive Adder:", pos(1))
	fmt.Println("Positive Adder:", pos(2))
	fmt.Println("Negative Adder:", neg(-1))
	fmt.Println("Negative Adder:", neg(-2))

	// Recursion in go
	fmt.Println("\nRecursion example:")
	num := 5
	fmt.Printf("Factorial of %d is: %d\n", num, fact(num))

	// Anonymous Recursive Function in golang
	fmt.Println("\nAnonymous Recursive Function example:")
	
	var fib func(n int) int // its mandatory to declare the anonymous method before using it in recursion
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	fmt.Printf("Fibonacci of %d is: %d\n", 10, fib(10))

	// Use of defer keyword
	defer fmt.Println("\nThis message is printed at the end of the main function.")
}
