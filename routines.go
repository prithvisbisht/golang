/*
Goroutines in Go let functions run concurrently, using less memory than traditional threads.
Every Go program starts with a main Goroutine, and if it exits, all others stop.
Go keywords like `go` and `defer` help manage Goroutines.
*/

package main

import (
	"fmt"
	"time"
)

func displayBasicRoutine(str string) {
	for i := 0; i < 3; i++ {
		fmt.Println(str)
	}
}
func displaySleepRoutine(s string) {
	for i := 0; i < 3; i++ {
		time.Sleep(500 * time.Millisecond)
		fmt.Println(s)
	}
}

// For goroutine 1
func Aname() {
    arr1 := [4]string{"Rohit", "Suman", "Aman", "Ria"}
    for t1 := 0; t1 <= 3; t1++ {
        time.Sleep(150 * time.Millisecond)
        fmt.Printf("%s\n", arr1[t1])
    }
}

// For goroutine 2
func Aid() {
    arr2 := [4]int{300, 301, 302, 303}
    for t2 := 0; t2 <= 3; t2++ {
        time.Sleep(500 * time.Millisecond)
        fmt.Printf("%d\n", arr2[t2])
    }
}


func main() {
	fmt.Println("Goroutines without sleep in Go")
	go displayBasicRoutine("Hello, Goroutine!") // Runs concurrently
	displayBasicRoutine("Hello, Main!")         // Only this will run before the program exits as program does not wait for Goroutines to finish.

	fmt.Println("Goroutines with sleep in Go")
	go displaySleepRoutine("Hello, Goroutine with Sleep!") // Runs concurrently
	displaySleepRoutine("Hello, Main with Sleep!")         // This will run and wait for the Goroutine to finish as it has sleep time.

	// Anonymous Goroutine
	fmt.Println("Anonymous Goroutine in Go")
	go func(s string) {
		for i := 0; i < 3; i++ {
			fmt.Println(s)
			time.Sleep(500 * time.Millisecond)
		}
	}("Hello from Anonymous Goroutine!")

	time.Sleep(2 * time.Second) // Allow Goroutine to finish
	fmt.Println("Main function complete.")

	// Note: The main function will exit before the Goroutines finish if we don't add a sleep or wait mechanism.

	// Multiple Goroutines
	fmt.Println("\nMultiple Goroutines in Go")

	// calling Multiple Goroutines
    go Aname()
    go Aid()

    time.Sleep(3500 * time.Millisecond)
    fmt.Println("\n!...Main Go-routine End...!")
}
